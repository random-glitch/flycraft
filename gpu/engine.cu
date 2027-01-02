#include <cuda_runtime.h>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <vector>

typedef uint32_t u32;
typedef unsigned long long u64;
typedef long long i64;

#define D 18
#define MIN_STATE (-8388608LL)
#define MAX_STATE 8388607LL
#define VTH 104262LL
#define GAIN 327LL
#define DEC 64238LL
#define HASH_INIT 0xCBF29CE484222325ULL
#define HASH_K 0x9E3779B97F4A7C15ULL

static void fail(const char* message) {
  std::fprintf(stderr, "%s\n", message);
  std::exit(1);
}

#define CK(x) do { cudaError_t e = (x); if (e != cudaSuccess) { std::fprintf(stderr, "CUDA %s: %s\n", #x, cudaGetErrorString(e)); std::exit(1); } } while (0)

__device__ static inline u32 rng24(u32 seed, u32 step, u32 id) {
  u32 h = seed + step * 0x9E3779B1u + id * 0x85EBCA77u;
  for (int i = 0; i < 2; i++) {
    h ^= h >> 16;
    h *= 0x85EBCA6Bu;
    h ^= h >> 13;
    h *= 0xC2B2AE35u;
    h ^= h >> 16;
  }
  return h >> 8;
}

__device__ static inline i64 roundShift(i64 x, int shift) {
  return (x + (1LL << (shift - 1))) >> shift;
}

__global__ void arriveKernel(u32 count, const u32* sources, const u32* csr,
                             const u32* targets, const int32_t* weights, i64* acc) {
  u32 i = blockIdx.x * blockDim.x + threadIdx.x;
  if (i >= count) return;
  u32 source = sources[i];
  for (u32 j = csr[source]; j < csr[source + 1]; j++) {
    i64 delta = (i64)weights[j] * 256LL;
    atomicAdd((unsigned long long*)&acc[targets[j]], (unsigned long long)delta);
  }
}

__global__ void updateKernel(u32 n, u32 step, u32 seed, i64* v, i64* g,
                             unsigned char* r, u32* counts, i64* acc,
                             const unsigned char* groups, const u32* rates,
                             u32* fireBlocks, u64* stats) {
  u32 i = blockIdx.x * blockDim.x + threadIdx.x;
  if (i >= n) return;
  i64 G = g[i] + acc[i];
  acc[i] = 0;
  if (G < MIN_STATE) {
    G = MIN_STATE;
    atomicAdd(&stats[1], 1ULL);
  } else if (G > MAX_STATE) {
    G = MAX_STATE;
    atomicAdd(&stats[1], 1ULL);
  }
  i64 V = v[i];
  int R = r[i];
  bool awake = R == 0;
  if (awake) {
    i64 delta = roundShift(((G * 16LL) - V) * GAIN, 16);
    i64 next = V + delta;
    if (next < MIN_STATE) {
      next = MIN_STATE;
      atomicAdd(&stats[2], 1ULL);
    } else if (next > MAX_STATE) {
      next = MAX_STATE;
      atomicAdd(&stats[2], 1ULL);
    }
    V = next;
  }
  G = roundShift(G * DEC, 16);
  u32 rate = rates[groups[i]];
  bool fire = rate != 0 ? rng24(seed, step, i) < rate : awake && V > VTH;
  if (fire) {
    V = 0;
    G = 0;
    R = 21;
    atomicAdd(&counts[i], 1u);
    atomicAdd(&stats[0], 1ULL);
    atomicOr(&fireBlocks[i >> 4], 1u << (i & 15));
  } else if (R != 0) {
    R--;
  }
  v[i] = V;
  g[i] = G;
  r[i] = (unsigned char)R;
}

__global__ void hashKernel(const u32* fireBlocks, u64* hash, u32 blocks, u32 step) {
  if (blockIdx.x != 0 || threadIdx.x != 0) return;
  u64 h = *hash;
  for (u32 b = 0; b < blocks; b++) {
    u32 mask = fireBlocks[b];
    if (mask != 0) {
      u64 word = ((u64)step << 32) | ((u64)(b & 0x3FFF) << 16) | (u64)mask;
      u64 t = h + (word ^ HASH_K);
      h = (t << 13 | t >> 51) ^ (t >> 17);
    }
  }
  *hash = h;
}

struct HostGraph {
  u32 n;
  u32 e;
  u32 capacity;
  std::vector<u32> csr;
  std::vector<u32> targets;
  std::vector<int32_t> weights;
  std::vector<u32> rates;
  std::vector<unsigned char> groups;
};

template<class T> static void get(FILE* f, T& value) {
  if (std::fread(&value, sizeof(T), 1, f) != 1) fail("short graph input");
}

template<class T> static void getArray(FILE* f, std::vector<T>& values) {
  if (!values.empty() && std::fread(values.data(), sizeof(T), values.size(), f) != values.size()) fail("short graph input");
}

template<class T> static void put(FILE* f, const T& value) {
  if (std::fwrite(&value, sizeof(T), 1, f) != 1) fail("short result output");
}

template<class T> static void putArray(FILE* f, const std::vector<T>& values) {
  if (!values.empty() && std::fwrite(values.data(), sizeof(T), values.size(), f) != values.size()) fail("short result output");
}

template<class T> static void putArray(FILE* f, const T* values, size_t count) {
  if (count != 0 && std::fwrite(values, sizeof(T), count, f) != count) fail("short result output");
}

static u32 parseU32(const char* text) {
  char* end = nullptr;
  unsigned long long value = std::strtoull(text, &end, 10);
  if (end == text || *end != '\0' || value > 0xFFFFFFFFULL) fail("invalid numeric argument");
  return (u32)value;
}

static HostGraph readGraph(const char* path) {
  FILE* f = std::fopen(path, "rb");
  if (!f) fail("cannot open graph input");
  HostGraph g;
  char magic[4];
  if (std::fread(magic, 1, 4, f) != 4 || magic[0] != 'G' || magic[1] != 'P' || magic[2] != 'U' || magic[3] != '1') fail("bad graph magic");
  get(f, g.n);
  get(f, g.e);
  get(f, g.capacity);
  if (g.n == 0 || g.capacity == 0) fail("invalid graph dimensions");
  g.rates.resize(32);
  getArray(f, g.rates);
  g.csr.resize((size_t)g.n + 1);
  getArray(f, g.csr);
  g.targets.resize(g.e);
  g.weights.resize(g.e);
  for (u32 i = 0; i < g.e; i++) {
    get(f, g.targets[i]);
    get(f, g.weights[i]);
  }
  g.groups.resize(g.n);
  getArray(f, g.groups);
  if (std::fgetc(f) != EOF) fail("trailing graph input");
  std::fclose(f);
  if (g.csr[0] != 0) fail("invalid CSR start");
  for (u32 i = 1; i <= g.n; i++) {
    if (g.csr[i] < g.csr[i - 1]) fail("decreasing CSR");
  }
  if (g.csr[g.n] != g.e) fail("CSR link count mismatch");
  for (u32 i = 0; i < g.e; i++) {
    if (g.targets[i] >= g.n) fail("target out of range");
  }
  for (u32 i = 0; i < g.n; i++) {
    if (g.groups[i] >= 32) fail("group out of range");
  }
  return g;
}

template<class T> static T* deviceAlloc(size_t count) {
  if (count == 0) return nullptr;
  T* p = nullptr;
  CK(cudaMalloc(&p, count * sizeof(T)));
  CK(cudaMemset(p, 0, count * sizeof(T)));
  return p;
}

template<class T> static void deviceUpload(T* destination, const std::vector<T>& source) {
  if (!source.empty()) CK(cudaMemcpy(destination, source.data(), source.size() * sizeof(T), cudaMemcpyHostToDevice));
}

int main(int argc, char** argv) {
  if (argc != 6) fail("usage: engine graph result seed steps capacity");
  int deviceCount = 0;
  cudaError_t deviceError = cudaGetDeviceCount(&deviceCount);
  if (deviceError == cudaErrorNoDevice || (deviceError == cudaSuccess && deviceCount == 0)) {
    std::fprintf(stderr, "no CUDA device\n");
    return 2;
  }
  CK(deviceError);
  cudaDeviceProp properties;
  CK(cudaGetDeviceProperties(&properties, 0));
  std::printf("GPU %s\n", properties.name);
  std::fflush(stdout);
  HostGraph graph = readGraph(argv[1]);
  u32 seed = parseU32(argv[3]);
  u32 steps = parseU32(argv[4]);
  u32 capacity = parseU32(argv[5]);
  if (capacity != graph.capacity) fail("queue capacity mismatch");
  u32 n = graph.n;
  u32 blocks = (n + 15) / 16;
  u32 sourceCapacity = capacity < n ? capacity : n;
  u32* csr = deviceAlloc<u32>((size_t)n + 1);
  u32* targets = deviceAlloc<u32>(graph.e);
  int32_t* weights = deviceAlloc<int32_t>(graph.e);
  u32* rates = deviceAlloc<u32>(32);
  unsigned char* groups = deviceAlloc<unsigned char>(n);
  i64* v = deviceAlloc<i64>(n);
  i64* g = deviceAlloc<i64>(n);
  i64* acc = deviceAlloc<i64>(n);
  unsigned char* r = deviceAlloc<unsigned char>(n);
  u32* counts = deviceAlloc<u32>(n);
  u32* fireBlocks = deviceAlloc<u32>(blocks);
  u32* sources = deviceAlloc<u32>(sourceCapacity);
  u64* stats = deviceAlloc<u64>(3);
  u64* hash = deviceAlloc<u64>(1);
  deviceUpload(csr, graph.csr);
  deviceUpload(targets, graph.targets);
  deviceUpload(weights, graph.weights);
  deviceUpload(rates, graph.rates);
  deviceUpload(groups, graph.groups);
  u64 initialHash = HASH_INIT;
  CK(cudaMemcpy(hash, &initialHash, sizeof(initialHash), cudaMemcpyHostToDevice));
  std::vector<u32> delay[D];
  std::vector<u32> hostFire(blocks);
  std::vector<u32> hostCounts(n);
  u64 hostStats[3];
  u64 hostHash = HASH_INIT;
  FILE* output = std::fopen(argv[2], "wb");
  if (!output) fail("cannot open result output");
  char resultMagic[4] = {'G', 'P', 'R', '1'};
  if (std::fwrite(resultMagic, 1, 4, output) != 4) fail("short result header");
  put(output, n);
  put(output, steps);
  u32 reserved = 0;
  put(output, reserved);
  for (u32 step = 0; step < steps; step++) {
    int slot = step % D;
    std::vector<u32> arriving;
    arriving.swap(delay[slot]);
    if (arriving.size() > capacity) fail("arrival queue overflow");
    if (!arriving.empty()) {
      CK(cudaMemcpy(sources, arriving.data(), arriving.size() * sizeof(u32), cudaMemcpyHostToDevice));
      arriveKernel<<<(arriving.size() + 255) / 256, 256>>>(arriving.size(), sources, csr, targets, weights, acc);
      CK(cudaGetLastError());
    }
    CK(cudaMemset(fireBlocks, 0, blocks * sizeof(u32)));
    updateKernel<<<(n + 255) / 256, 256>>>(n, step, seed, v, g, r, counts, acc, groups, rates, fireBlocks, stats);
    CK(cudaGetLastError());
    hashKernel<<<1, 1>>>(fireBlocks, hash, blocks, step);
    CK(cudaGetLastError());
    CK(cudaDeviceSynchronize());
    CK(cudaMemcpy(hostFire.data(), fireBlocks, blocks * sizeof(u32), cudaMemcpyDeviceToHost));
    CK(cudaMemcpy(&hostHash, hash, sizeof(hostHash), cudaMemcpyDeviceToHost));
    CK(cudaMemcpy(hostStats, stats, sizeof(hostStats), cudaMemcpyDeviceToHost));
    std::vector<u32> fired;
    for (u32 b = 0; b < blocks; b++) {
      u32 mask = hostFire[b];
      for (u32 lane = 0; lane < 16; lane++) {
        if (mask & (1u << lane)) {
          u32 id = b * 16 + lane;
          if (id >= n) fail("padding fired");
          fired.push_back(id);
        }
      }
    }
    if (fired.size() > capacity) fail("firing queue overflow");
    put(output, step);
    u32 firedCount = (u32)fired.size();
    put(output, firedCount);
    put(output, hostHash);
    put(output, hostStats[0]);
    put(output, hostStats[1]);
    put(output, hostStats[2]);
    putArray(output, fired);
    delay[slot] = fired;
  }
  CK(cudaMemcpy(hostCounts.data(), counts, n * sizeof(u32), cudaMemcpyDeviceToHost));
  CK(cudaMemcpy(hostStats, stats, sizeof(hostStats), cudaMemcpyDeviceToHost));
  CK(cudaMemcpy(&hostHash, hash, sizeof(hostHash), cudaMemcpyDeviceToHost));
  put(output, hostHash);
  put(output, hostStats[0]);
  put(output, hostStats[1]);
  put(output, hostStats[2]);
  putArray(output, hostCounts.data(), hostCounts.size());
  if (std::fclose(output) != 0) fail("close result output");
  return 0;
}
