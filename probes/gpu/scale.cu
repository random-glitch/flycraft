// How big a fly-like spiking brain can one GPU run in real time? K copies of the wiring, links rewired across copies.
// Every spike takes 18 steps to land, so 18 steps run per launch without changing the result.
#include <cstdio>
#include <cstdlib>
#include <vector>
#include <string>
#include <chrono>
#include <cuda_runtime.h>
#define D 18
#define CK(x) do{cudaError_t e=(x); if(e){printf("%s: %s\n",#x,cudaGetErrorString(e)); exit(1);}}while(0)
typedef unsigned u32;
__host__ __device__ static inline u32 mix(u32 x){x^=x>>16;x*=0x85EBCA6Bu;x^=x>>13;x*=0xC2B2AE35u;return x^(x>>16);}
struct Q{u32 e; u32 cs;};
__global__ void tile(u32 E0,int N0,int K,const int*p0,const short*w0,int*post,short*w,u32 from,u32 cnt,int local){
  u32 i=blockIdx.x*blockDim.x+threadIdx.x; if(i>=cnt)return; u32 e=from+i; u32 k0=e%E0;
  post[e]=p0[k0]+N0*(int)(mix(e*2246822519u+3)%100<(u32)local? e/E0 : mix(e*2654435761u+7)%K); w[e]=w0[k0];
}
__global__ void update(int N,int N0,u32 E0,u32 t0,int*v,int*g,unsigned char*r,int*acc,const u32*ptr,const u32*prob,Q*q,u32*qn,u32 cap,int*cnt){
  int i=blockIdx.x*blockDim.x+threadIdx.x; if(i>=N)return; int b=i%N0; u32 c=i/N0;
  int V=v[i],G=g[i]; int R=r[i]; u32 p=prob[b]; int n=0;
  for(int s=0;s<D;s++){
    int a=acc[(size_t)s*N+i]; if(a){G+=a<<8; acc[(size_t)s*N+i]=0;}
    bool act=R==0; if(act) V+=(int)((((long long)(G<<4)-V)*GAIN+32768)>>16);
    G=(int)(((long long)G*DEC+32768)>>16);
    bool f=p? mix((u32)i*0x9E3779B1u+(t0+s)*0x85EBCA77u)<p : (act&&V>VTH);
    if(f){V=0;G=0;R=21;n++; u32 e=ptr[b]+c*E0,z=ptr[b+1]+c*E0; u32 m=(z-e+63)/64;
      if(m){u32 o=atomicAdd(qn+s,m); for(u32 j=0;j<m&&o+j<cap;j++){u32 l=z-e-64*j; q[s*cap+o+j]={e+64*j,(l<64?l:64)<<8|(u32)s};}}
    } else if(R)R--;
  }
  v[i]=V;g[i]=G;r[i]=R; if(n)cnt[i]+=n;
}
__global__ void deliver(u32 n,int N,const Q*q,const int*post,const short*w,int*acc){
  u32 i=blockIdx.x*blockDim.x+threadIdx.x; u32 j=i>>6,l=i&63; if(j>=n)return; Q x=q[j]; if(l>=x.cs>>8)return;
  atomicAdd(&acc[(size_t)(x.cs&255)*N+post[x.e+l]],(int)w[x.e+l]);
}
template<class T> std::vector<T> rd(std::string f){FILE*h=fopen(f.c_str(),"rb"); if(!h){perror(f.c_str());exit(1);} fseek(h,0,SEEK_END); size_t n=ftell(h)/sizeof(T); rewind(h); std::vector<T>a(n); if(fread(a.data(),sizeof(T),n,h)!=n)exit(1); fclose(h); return a;}
template<class T> T* up(const std::vector<T>&a){T*p; CK(cudaMalloc(&p,a.size()*sizeof(T))); CK(cudaMemcpy(p,a.data(),a.size()*sizeof(T),cudaMemcpyHostToDevice)); return p;}
template<class T> T* al(size_t n){T*p; CK(cudaMalloc(&p,n*sizeof(T))); CK(cudaMemset(p,0,n*sizeof(T))); return p;}
int main(int c,char**a){
  std::string d=a[1]; cudaDeviceProp pr; CK(cudaGetDeviceProperties(&pr,0)); printf("%s\n",pr.name);
  auto ptr=rd<u32>(d+"/ptr.bin"); auto post=rd<int>(d+"/post.bin"); auto w=rd<short>(d+"/w.bin"); int N0=ptr.size()-1; u32 E0=post.size();
  u32*dp=up(ptr); int*p0=up(post); short*w0=up(w); const u32 cap=1u<<19; Q*q=al<Q>((size_t)cap*D); u32*qn=al<u32>(D); const int LOCAL=getenv("LOCAL")?atoi(getenv("LOCAL")):0; printf("links kept inside their own region: %d%%\n",LOCAL);
  for(int ai=2;ai<c;ai++){ int K=atoi(a[ai]); int N=N0*K; u32 E=E0*K;
    int*P=al<int>(E); short*W=al<short>(E); for(u32 f=0;f<E;f+=E0) tile<<<(E0+255)/256,256>>>(E0,N0,K,p0,w0,P,W,f,E0,LOCAL);
    int*v=al<int>(N),*g=al<int>(N),*acc=al<int>((size_t)N*D),*cnt=al<int>(N); unsigned char*r=al<unsigned char>(N);
    for(std::string nm:{"quiet","busy"}){ u32*pb=up(rd<u32>(d+"/"+nm+".p"));
      CK(cudaMemset(v,0,4ull*N));CK(cudaMemset(g,0,4ull*N));CK(cudaMemset(r,0,N));CK(cudaMemset(acc,0,4ull*N*D));CK(cudaMemset(cnt,0,4ull*N));
      u32 t=0; double worst=0,links=0; bool ovf=false; auto T0=std::chrono::steady_clock::now(); auto Tp=T0; const int B0=100,B=656;
      for(int b=0;b<B;b++){
        if(b==B0){CK(cudaDeviceSynchronize());
          if(K==1){std::vector<int>h(N); CK(cudaMemcpy(h.data(),cnt,4ull*N,cudaMemcpyDeviceToHost)); auto ref=rd<int>(d+"/"+nm+".ref"); long bad=0,s=0; for(int i=0;i<N;i++){bad+=h[i]!=ref[i];s+=h[i];} printf("  check %s: %ld spikes, %ld neurons differ from the integer model\n",nm.c_str(),s,bad);}
          T0=Tp=std::chrono::steady_clock::now();}
        CK(cudaMemset(qn,0,4*D)); update<<<(N+255)/256,256>>>(N,N0,E0,t,v,g,r,acc,dp,pb,q,qn,cap,cnt);
        u32 ns[D],n=0; CK(cudaMemcpy(ns,qn,4*D,cudaMemcpyDeviceToHost));
        for(int s=0;s<D;s++){if(ns[s]>cap){ovf=true;ns[s]=cap;} n+=ns[s]; if(ns[s]) deliver<<<(ns[s]+3)/4,256>>>(ns[s],N,q+(size_t)s*cap,P,W,acc);} t+=D; if(b>=B0)links+=n;
        auto x=std::chrono::steady_clock::now(); double dt=std::chrono::duration<double>(x-Tp).count(); Tp=x; if(b>B0&&dt>worst)worst=dt;
      }
      CK(cudaDeviceSynchronize()); double s=std::chrono::duration<double>(std::chrono::steady_clock::now()-T0).count(), bt=(B-B0)*D*1e-4;
      long sp=0; {std::vector<int>h(N); CK(cudaMemcpy(h.data(),cnt,4ull*N,cudaMemcpyDeviceToHost)); for(int x:h)sp+=x;}
      printf("%5.2fM neurons %5.0fM links %-5s %.2fx real time (%.2f s for %.2f s of brain), spikes/step/139k %.0f, worst 1.8ms batch %.2f ms%s\n",N/1e6,E/1e6,nm.c_str(),bt/s,s,bt,sp/(double)(B*D)/K,worst*1e3,ovf?" OVERFLOW":""); fflush(stdout); cudaFree(pb);
    }
    size_t fr,to; cudaMemGetInfo(&fr,&to); printf("      GPU memory free with this loaded: %.1f GB\n",fr/1e9);
    for(void*x:{(void*)P,(void*)W,(void*)v,(void*)g,(void*)acc,(void*)cnt,(void*)r})cudaFree(x);
  }
}
