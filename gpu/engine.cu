#include <cuda_runtime.h>
#include <array>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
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
#define I64_MAX 0x7FFFFFFFFFFFFFFFLL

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

__device__ static inline bool mulNonNegative(i64 a, i64 b, i64* out) {
  if (a < 0 || b < 0) return false;
  if (a != 0 && b > I64_MAX / a) return false;
  *out = a * b;
  return true;
}

__device__ static inline bool roundNonNegative(i64 x, int shift, i64* out) {
  if (x < 0 || shift <= 0 || shift >= 63) return false;
  i64 half = 1LL << (shift - 1);
  if (x > I64_MAX - half) return false;
  *out = (x + half) >> shift;
  return true;
}

__global__ void arriveKernel(u32 count, const u32* sources, const u32* csr,
                             const u32* targets, const int32_t* weights, i64* acc, u32* touched) {
  u32 i = blockIdx.x * blockDim.x + threadIdx.x;
  if (i >= count) return;
  u32 source = sources[i];
  for (u32 j = csr[source]; j < csr[source + 1]; j++) {
    i64 delta = (i64)weights[j] * 256LL;
    atomicAdd((unsigned long long*)&acc[targets[j]], (unsigned long long)delta);
    atomicOr(&touched[targets[j]], 1u);
  }
}

__global__ void arrivePlasticKernel(u32 count, const u32* sources, const u32* plasticStart, const u32* plasticEnd,
                                    const u32* targets, const i64* weights, const u32* flags, i64* acc, u32* touched) {
  u32 i = blockIdx.x * blockDim.x + threadIdx.x;
  if (i >= count) return;
  u32 source = sources[i];
  for (u32 j = plasticStart[source]; j < plasticEnd[source]; j++) {
    i64 delta = weights[j];
    if (flags[j] & 1u) delta = -delta;
    atomicAdd((unsigned long long*)&acc[targets[j]], (unsigned long long)delta);
    atomicOr(&touched[targets[j]], 1u);
  }
}

__global__ void updateKernel(u32 n, u32 step, u32 seed, i64* v, i64* g,
                             unsigned char* r, u32* counts, i64* acc, u32* touched,
                             const unsigned char* groups, const u32* rates,
                             u32* fireBlocks, u32* newFireBlocks, u64* stats) {
  u32 i = blockIdx.x * blockDim.x + threadIdx.x;
  if (i >= n) return;
  i64 G = g[i];
  if (touched[i] != 0) {
    G = g[i] + acc[i];
    acc[i] = 0;
    touched[i] = 0;
    if (G < MIN_STATE) {
      G = MIN_STATE;
      atomicAdd(&stats[1], 1ULL);
    } else if (G > MAX_STATE) {
      G = MAX_STATE;
      atomicAdd(&stats[1], 1ULL);
    }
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
    atomicOr(&newFireBlocks[i >> 4], 1u << (i & 15));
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

__global__ void learnKernel(u32 count, const u32* memories, const u32* flags,
                            const i64* initial, i64* weights, const u32* dan,
                            const u32* counts, i64 kDep, i64 lam, u32* error) {
  u32 i = blockIdx.x * blockDim.x + threadIdx.x;
  if (i >= count) return;
  i64 dans = 0;
  for (u32 k = 0; k < 12; k++) dans += (i64)counts[dan[k]];
  i64 w = weights[i];
  i64 w0 = initial[i];
  if (dans > 0 && (flags[i] & 2u)) {
    i64 product = 0;
    i64 depression = 0;
    if (!mulNonNegative((i64)counts[memories[i]], dans, &product) ||
        !mulNonNegative(product, w0, &product) ||
        !mulNonNegative(product, kDep, &product) ||
        !roundNonNegative(product, 30, &depression)) {
      atomicOr(error, 1u);
      return;
    }
    w -= depression;
  }
  i64 minimum = (w0 * 6554LL + (1LL << 15)) >> 16;
  if (w < minimum) w = minimum;
  if (w > w0) w = w0;
  i64 product = 0;
  i64 recovery = 0;
  if (!mulNonNegative(w0 - w, lam, &product) ||
      !roundNonNegative(product, 16, &recovery) || recovery > I64_MAX - w) {
    atomicOr(error, 1u);
    return;
  }
  w += recovery;
  if (w < 0 || w > 0x7FFFFFFFLL) {
    atomicOr(error, 1u);
    return;
  }
  weights[i] = w;
}

struct HostGraph {
  u32 n;
  u32 e;
  u32 capacity;
  u32 plasticCount;
  std::vector<u32> csr;
  std::vector<u32> targets;
  std::vector<int32_t> weights;
  std::vector<u32> rates;
  std::vector<unsigned char> groups;
  std::vector<u32> plasticStart;
  std::vector<u32> plasticEnd;
  std::vector<u32> plasticTargets;
  std::vector<u32> plasticMemories;
  std::vector<u32> plasticShuffled;
  std::vector<u32> plasticFlags;
  std::vector<i64> plasticInitial;
  std::vector<i64> plasticWeights;
  std::vector<u32> dan;
};

struct HostState {
  u32 step;
  u64 capacity;
  std::vector<i64> v;
  std::vector<i64> g;
  std::vector<unsigned char> r;
  std::vector<u32> counts;
  std::vector<i64> acc;
  std::vector<unsigned char> touched;
  std::vector<u32> fire;
  std::vector<u32> delay[D];
  u64 stats[4];
  std::vector<i64> initial;
  std::vector<i64> current;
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

static i64 parseNonNegative(const char* text) {
  char* end = nullptr;
  unsigned long long value = std::strtoull(text, &end, 10);
  if (end == text || *end != '\0' || value > (unsigned long long)I64_MAX) fail("invalid learning parameter");
  return (i64)value;
}

static HostGraph readGraph(const char* path) {
  FILE* f = std::fopen(path, "rb");
  if (!f) fail("cannot open graph input");
  HostGraph g;
  char magic[4];
  if (std::fread(magic, 1, 4, f) != 4) fail("short graph input");
  bool plasticMode = false;
  if (magic[0] == 'G' && magic[1] == 'P' && magic[2] == 'U' && magic[3] == '2') {
    plasticMode = true;
  } else if (magic[0] != 'G' || magic[1] != 'P' || magic[2] != 'U' || magic[3] != '1') {
    fail("bad graph magic");
  }
  get(f, g.n);
  get(f, g.e);
  get(f, g.capacity);
  g.plasticCount = 0;
  if (plasticMode) get(f, g.plasticCount);
  if (g.n == 0 || g.capacity == 0 || (plasticMode && g.plasticCount == 0)) fail("invalid graph dimensions");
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
  if (plasticMode) {
    g.plasticStart.resize(g.n);
    getArray(f, g.plasticStart);
    g.plasticEnd.resize(g.n);
    getArray(f, g.plasticEnd);
    g.plasticTargets.resize(g.plasticCount);
    getArray(f, g.plasticTargets);
    g.plasticMemories.resize(g.plasticCount);
    getArray(f, g.plasticMemories);
    g.plasticShuffled.resize(g.plasticCount);
    getArray(f, g.plasticShuffled);
    g.plasticFlags.resize(g.plasticCount);
    getArray(f, g.plasticFlags);
    g.plasticInitial.resize(g.plasticCount);
    getArray(f, g.plasticInitial);
    g.plasticWeights.resize(g.plasticCount);
    getArray(f, g.plasticWeights);
    g.dan.resize(12);
    getArray(f, g.dan);
  }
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
  if (plasticMode) {
    for (u32 i = 0; i < g.n; i++) {
      if (g.plasticStart[i] > g.plasticEnd[i] || g.plasticEnd[i] > g.plasticCount) fail("plastic row out of range");
    }
    for (u32 i = 0; i < g.plasticCount; i++) {
      if (g.plasticTargets[i] >= g.n || g.plasticMemories[i] >= g.n || g.plasticShuffled[i] >= g.n) fail("plastic neuron out of range");
      if ((g.plasticFlags[i] & ~3u) != 0) fail("invalid plastic flags");
      if (g.plasticInitial[i] < 0 || g.plasticInitial[i] > 0x7FFFFFFFLL || g.plasticWeights[i] < 0 || g.plasticWeights[i] > 0x7FFFFFFFLL) fail("plastic weight out of range");
    }
    for (u32 i = 0; i < 12; i++) {
      if (g.dan[i] >= g.n) fail("DAN neuron out of range");
    }
  }
  return g;
}

static int identityHexDigit(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  return -1;
}

static void parseIdentity(const char* text, std::array<unsigned char, 32>& identity) {
  if (std::strlen(text) != 64) fail("invalid snapshot identity length");
  for (size_t i = 0; i < identity.size(); i++) {
    int high = identityHexDigit(text[i * 2]);
    int low = identityHexDigit(text[i * 2 + 1]);
    if (high < 0 || low < 0) fail("invalid snapshot identity");
    identity[i] = (unsigned char)((high << 4) | low);
  }
  if (text[64] != '\0') fail("invalid snapshot identity length");
}

static HostState readSnapshot(const char* path, const HostGraph& graph, const std::array<unsigned char, 32>& identity) {
  FILE* f = std::fopen(path, "rb");
  if (!f) fail("cannot open snapshot input");
  HostState state;
  char magic[4];
  if (std::fread(magic, 1, 4, f) != 4) fail("short snapshot input");
  if (magic[0] != 'G' || magic[1] != 'P' || magic[2] != 'S' || magic[3] != '1') fail("bad snapshot magic");
  u32 version = 0;
  u32 flags = 0;
  get(f, version);
  get(f, flags);
  std::array<unsigned char, 32> gotIdentity;
  if (std::fread(gotIdentity.data(), 1, gotIdentity.size(), f) != gotIdentity.size()) fail("short snapshot identity");
  get(f, state.step);
  get(f, state.capacity);
  u32 n = 0;
  u32 plasticCount = 0;
  u32 blocks = 0;
  u32 reserved = 0;
  get(f, n);
  get(f, plasticCount);
  get(f, blocks);
  get(f, reserved);
  bool plasticMode = graph.plasticCount != 0;
  if (version != 1 || flags > 1 || flags != (plasticMode ? 1u : 0u) || reserved != 0) fail("invalid snapshot header");
  if (gotIdentity != identity) fail("snapshot identity mismatch");
  if (n != graph.n || plasticCount != graph.plasticCount || blocks != (u32)((u64(graph.n) + 15) / 16)) fail("snapshot graph dimensions mismatch");
  if (state.capacity != graph.capacity) fail("snapshot queue capacity mismatch");
  state.v.resize(graph.n);
  getArray(f, state.v);
  state.g.resize(graph.n);
  getArray(f, state.g);
  state.r.resize(graph.n);
  getArray(f, state.r);
  state.counts.resize(graph.n);
  getArray(f, state.counts);
  state.acc.resize(graph.n);
  getArray(f, state.acc);
  state.touched.resize(graph.n);
  getArray(f, state.touched);
  state.fire.resize(blocks);
  getArray(f, state.fire);
  for (int k = 0; k < 4; k++) get(f, state.stats[k]);
  for (int slot = 0; slot < D; slot++) {
    u32 count = 0;
    get(f, count);
    if (count > graph.n || count > graph.capacity) fail("snapshot delay count out of range");
    state.delay[slot].resize(count);
    getArray(f, state.delay[slot]);
    for (u32 i = 0; i < count; i++) {
      u32 source = state.delay[slot][i];
      if (source >= graph.n || i > 0 && source <= state.delay[slot][i - 1]) fail("snapshot delay source out of range");
    }
  }
  if (plasticMode) {
    state.initial.resize(graph.plasticCount);
    getArray(f, state.initial);
    state.current.resize(graph.plasticCount);
    getArray(f, state.current);
    if (state.initial != graph.plasticInitial) fail("snapshot initial weights mismatch");
  }
  if (std::fgetc(f) != EOF) fail("trailing snapshot input");
  std::fclose(f);
  for (u32 i = 0; i < graph.n; i++) {
    if (state.v[i] < MIN_STATE || state.v[i] > MAX_STATE || state.g[i] < MIN_STATE || state.g[i] > MAX_STATE || state.acc[i] < MIN_STATE || state.acc[i] > MAX_STATE) fail("snapshot neuron state out of range");
    if (state.r[i] > 21) fail("snapshot refractory value out of range");
    if (state.touched[i] > 1) fail("snapshot touched value out of range");
  }
  for (u32 b = 0; b < blocks; b++) {
    u64 remaining = (u64)graph.n - (u64)b * 16;
    u32 valid = 0xFFFFu;
    if (remaining < 16) {
      valid = remaining == 0 ? 0u : (1u << (u32)remaining) - 1u;
    }
    if ((state.fire[b] & ~valid) != 0) fail("snapshot fire mask padding bit out of range");
  }
  for (u32 i = 0; i < graph.plasticCount; i++) {
    if (state.initial[i] < 0 || state.initial[i] > 0x7FFFFFFFLL || state.current[i] < 0 || state.current[i] > 0x7FFFFFFFLL) fail("snapshot plastic weight out of range");
  }
  return state;
}

static void writeSnapshot(const char* path, const HostState& state, const std::array<unsigned char, 32>& identity) {
  FILE* f = std::fopen(path, "wb");
  if (!f) fail("cannot open snapshot output");
  char magic[4] = {'G', 'P', 'S', '1'};
  if (std::fwrite(magic, 1, 4, f) != 4) fail("short snapshot output");
  put(f, 1u);
  bool plasticMode = !state.initial.empty();
  put(f, (u32)(plasticMode ? 1 : 0));
  if (std::fwrite(identity.data(), 1, identity.size(), f) != identity.size()) fail("short snapshot identity");
  put(f, state.step);
  put(f, state.capacity);
  put(f, (u32)state.v.size());
  put(f, (u32)state.initial.size());
  put(f, (u32)state.fire.size());
  u32 reserved = 0;
  put(f, reserved);
  putArray(f, state.v);
  putArray(f, state.g);
  putArray(f, state.r);
  putArray(f, state.counts);
  putArray(f, state.acc);
  putArray(f, state.touched);
  putArray(f, state.fire);
  for (int k = 0; k < 4; k++) put(f, state.stats[k]);
  for (int slot = 0; slot < D; slot++) {
    put(f, (u32)state.delay[slot].size());
    putArray(f, state.delay[slot]);
  }
  if (plasticMode) {
    putArray(f, state.initial);
    putArray(f, state.current);
  }
  if (std::fclose(f) != 0) fail("close snapshot output");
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
  if (argc < 2) fail("usage: engine graph result seed steps capacity [checkpoint kdep lam] [snapshot-in snapshot-out identity]");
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
  bool plasticMode = graph.plasticCount != 0;
  bool snapshotMode = !plasticMode && argc == 9 || plasticMode && argc == 12;
  if ((!plasticMode && argc != 6 && argc != 9) || (plasticMode && argc != 9 && argc != 12)) fail("wrong engine argument count");
  u32 seed = parseU32(argv[3]);
  u32 steps = parseU32(argv[4]);
  u32 capacity = parseU32(argv[5]);
  if (capacity != graph.capacity) fail("queue capacity mismatch");
  u32 checkpoint = 0;
  i64 kDep = 0;
  i64 lam = 0;
  if (plasticMode) {
    checkpoint = parseU32(argv[6]);
    kDep = parseNonNegative(argv[7]);
    lam = parseNonNegative(argv[8]);
    if (checkpoint == 0 || steps == 0 || (!snapshotMode && steps % checkpoint != 0)) fail("invalid plastic schedule");
  }
  u32 startStep = 0;
  HostState state;
  state.step = 0;
  state.capacity = capacity;
  state.v.assign(graph.n, 0);
  state.g.assign(graph.n, 0);
  state.r.assign(graph.n, 0);
  state.counts.assign(graph.n, 0);
  state.acc.assign(graph.n, 0);
  state.touched.assign(graph.n, 0);
  state.fire.assign((u32)((u64(graph.n) + 15) / 16), 0);
  state.stats[0] = 0;
  state.stats[1] = HASH_INIT;
  state.stats[2] = 0;
  state.stats[3] = 0;
  state.initial = graph.plasticInitial;
  state.current = graph.plasticWeights;
  std::array<unsigned char, 32> identity{};
  const char* snapshotIn = nullptr;
  const char* snapshotOut = nullptr;
  bool resumed = false;
  if (snapshotMode) {
    snapshotIn = plasticMode ? argv[9] : argv[6];
    snapshotOut = plasticMode ? argv[10] : argv[7];
    parseIdentity(plasticMode ? argv[11] : argv[8], identity);
    if (!(snapshotIn[0] == '-' && snapshotIn[1] == '\0')) {
      state = readSnapshot(snapshotIn, graph, identity);
      startStep = state.step;
      resumed = true;
    }
    if ((u64)startStep + (u64)steps > 0xFFFFFFFFULL) fail("snapshot step range overflow");
    if (resumed && plasticMode) graph.plasticWeights = state.current;
  }
  u32 n = graph.n;
  u32 blocks = (u32)((u64(n) + 15) / 16);
  u32 sourceCapacity = capacity < n ? capacity : n;
  u32* csr = deviceAlloc<u32>((size_t)n + 1);
  u32* targets = deviceAlloc<u32>(graph.e);
  int32_t* weights = deviceAlloc<int32_t>(graph.e);
  u32* rates = deviceAlloc<u32>(32);
  unsigned char* groups = deviceAlloc<unsigned char>(n);
  u32* plasticStart = deviceAlloc<u32>(graph.plasticStart.size());
  u32* plasticEnd = deviceAlloc<u32>(graph.plasticEnd.size());
  u32* plasticTargets = deviceAlloc<u32>(graph.plasticTargets.size());
  u32* plasticMemories = deviceAlloc<u32>(graph.plasticMemories.size());
  u32* plasticFlags = deviceAlloc<u32>(graph.plasticFlags.size());
  i64* plasticInitial = deviceAlloc<i64>(graph.plasticInitial.size());
  i64* plasticWeights = deviceAlloc<i64>(graph.plasticWeights.size());
  u32* dan = deviceAlloc<u32>(graph.dan.size());
  i64* v = deviceAlloc<i64>(n);
  i64* g = deviceAlloc<i64>(n);
  i64* acc = deviceAlloc<i64>(n);
  unsigned char* r = deviceAlloc<unsigned char>(n);
  u32* counts = deviceAlloc<u32>(n);
  u32* touched = deviceAlloc<u32>(n);
  u32* fireBlocks = deviceAlloc<u32>(blocks);
  u32* newFireBlocks = deviceAlloc<u32>(blocks);
  u32* sources = deviceAlloc<u32>(sourceCapacity);
  u64* stats = deviceAlloc<u64>(3);
  u64* hash = deviceAlloc<u64>(1);
  u32* learningError = deviceAlloc<u32>(1);
  deviceUpload(csr, graph.csr);
  deviceUpload(targets, graph.targets);
  deviceUpload(weights, graph.weights);
  deviceUpload(rates, graph.rates);
  deviceUpload(groups, graph.groups);
  deviceUpload(plasticStart, graph.plasticStart);
  deviceUpload(plasticEnd, graph.plasticEnd);
  deviceUpload(plasticTargets, graph.plasticTargets);
  deviceUpload(plasticMemories, graph.plasticMemories);
  deviceUpload(plasticFlags, graph.plasticFlags);
  deviceUpload(plasticInitial, state.initial);
  deviceUpload(plasticWeights, state.current);
  deviceUpload(dan, graph.dan);
  deviceUpload(v, state.v);
  deviceUpload(g, state.g);
  deviceUpload(r, state.r);
  deviceUpload(counts, state.counts);
  deviceUpload(acc, state.acc);
  std::vector<u32> deviceTouched(n);
  for (u32 i = 0; i < n; i++) deviceTouched[i] = state.touched[i];
  deviceUpload(touched, deviceTouched);
  deviceUpload(fireBlocks, state.fire);
  u64 initialHash = state.stats[1];
  CK(cudaMemcpy(hash, &initialHash, sizeof(initialHash), cudaMemcpyHostToDevice));
  u64 deviceStats[3] = {state.stats[0], state.stats[2], state.stats[3]};
  CK(cudaMemcpy(stats, deviceStats, sizeof(deviceStats), cudaMemcpyHostToDevice));

  std::vector<u32> delay[D];
  for (int slot = 0; slot < D; slot++) delay[slot] = state.delay[slot];
  std::vector<u32> hostFire(blocks);
  std::vector<u32> hostCounts(n);
  std::vector<i64> hostPlasticWeights = state.current;
  u64 hostStats[3];
  u64 hostHash = state.stats[1];
  FILE* output = std::fopen(argv[2], "wb");
  if (!output) fail("cannot open result output");
  char resultMagic[4] = {'G', 'P', 'R', '1'};
  if (plasticMode) {
    resultMagic[3] = '2';
  }
  if (std::fwrite(resultMagic, 1, 4, output) != 4) fail("short result header");
  put(output, n);
  put(output, steps);
  u32 reserved = 0;
  put(output, reserved);
  if (plasticMode) {
    put(output, graph.plasticCount);
    put(output, checkpoint);
    putArray(output, state.current);
  }
  u64 endStep = (u64)startStep + (u64)steps;
  for (u32 step = startStep; (u64)step < endStep; step++) {
    int slot = step % D;
    std::vector<u32> arriving;
    arriving.swap(delay[slot]);
    if (arriving.size() > capacity) fail("arrival queue overflow");
    if (!arriving.empty()) {
      CK(cudaMemcpy(sources, arriving.data(), arriving.size() * sizeof(u32), cudaMemcpyHostToDevice));
      arriveKernel<<<(arriving.size() + 255) / 256, 256>>>(arriving.size(), sources, csr, targets, weights, acc, touched);
      CK(cudaGetLastError());
      if (plasticMode) {
        arrivePlasticKernel<<<(arriving.size() + 255) / 256, 256>>>(arriving.size(), sources, plasticStart, plasticEnd, plasticTargets, plasticWeights, plasticFlags, acc, touched);
        CK(cudaGetLastError());
      }
    }
    CK(cudaMemset(newFireBlocks, 0, blocks * sizeof(u32)));
    updateKernel<<<(n + 255) / 256, 256>>>(n, step, seed, v, g, r, counts, acc, touched, groups, rates, fireBlocks, newFireBlocks, stats);
    CK(cudaGetLastError());
    hashKernel<<<1, 1>>>(fireBlocks, hash, blocks, step);
    CK(cudaGetLastError());
    CK(cudaDeviceSynchronize());
    CK(cudaMemcpy(hostFire.data(), newFireBlocks, blocks * sizeof(u32), cudaMemcpyDeviceToHost));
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
    CK(cudaMemset(fireBlocks, 0, blocks * sizeof(u32)));
    CK(cudaMemset(newFireBlocks, 0, blocks * sizeof(u32)));
    if (plasticMode && (step + 1) % checkpoint == 0) {
      learnKernel<<<(graph.plasticCount + 255) / 256, 256>>>(graph.plasticCount, plasticMemories, plasticFlags, plasticInitial, plasticWeights, dan, counts, kDep, lam, learningError);
      CK(cudaGetLastError());
      CK(cudaDeviceSynchronize());
      u32 hostError = 0;
      CK(cudaMemcpy(&hostError, learningError, sizeof(hostError), cudaMemcpyDeviceToHost));
      if (hostError != 0) fail("plastic learning overflow or weight range error");
      CK(cudaMemcpy(hostPlasticWeights.data(), plasticWeights, hostPlasticWeights.size() * sizeof(i64), cudaMemcpyDeviceToHost));
      u32 index = (step + 1) / checkpoint - 1;
      if (snapshotMode) index -= startStep / checkpoint;
      put(output, index);
      putArray(output, hostPlasticWeights);
    }
  }
  CK(cudaMemcpy(hostCounts.data(), counts, n * sizeof(u32), cudaMemcpyDeviceToHost));
  CK(cudaMemcpy(hostStats, stats, sizeof(hostStats), cudaMemcpyDeviceToHost));
  CK(cudaMemcpy(&hostHash, hash, sizeof(hostHash), cudaMemcpyDeviceToHost));
  put(output, hostHash);
  put(output, hostStats[0]);
  put(output, hostStats[1]);
  put(output, hostStats[2]);
  putArray(output, hostCounts.data(), hostCounts.size());
  if (snapshotMode) {
    if (plasticMode) CK(cudaMemcpy(hostPlasticWeights.data(), plasticWeights, hostPlasticWeights.size() * sizeof(i64), cudaMemcpyDeviceToHost));
    HostState out;
    out.step = (u32)endStep;
    out.capacity = capacity;
    out.v.resize(n);
    out.g.resize(n);
    out.r.resize(n);
    out.acc.resize(n);
    out.touched.resize(n);
    out.fire.resize(blocks);
    CK(cudaMemcpy(out.v.data(), v, n * sizeof(i64), cudaMemcpyDeviceToHost));
    CK(cudaMemcpy(out.g.data(), g, n * sizeof(i64), cudaMemcpyDeviceToHost));
    CK(cudaMemcpy(out.r.data(), r, n * sizeof(unsigned char), cudaMemcpyDeviceToHost));
    CK(cudaMemcpy(out.acc.data(), acc, n * sizeof(i64), cudaMemcpyDeviceToHost));
    std::vector<u32> hostTouched(n);
    CK(cudaMemcpy(hostTouched.data(), touched, n * sizeof(u32), cudaMemcpyDeviceToHost));
    for (u32 i = 0; i < n; i++) out.touched[i] = hostTouched[i] != 0;
    CK(cudaMemcpy(out.fire.data(), fireBlocks, blocks * sizeof(u32), cudaMemcpyDeviceToHost));
    out.counts = hostCounts;
    out.stats[0] = hostStats[0];
    out.stats[1] = hostHash;
    out.stats[2] = hostStats[1];
    out.stats[3] = hostStats[2];
    for (int slot = 0; slot < D; slot++) out.delay[slot] = delay[slot];
    if (plasticMode) {
      out.initial = graph.plasticInitial;
      out.current = hostPlasticWeights;
    }
    writeSnapshot(snapshotOut, out, identity);
  }
  if (std::fclose(output) != 0) fail("close result output");
  return 0;
}
