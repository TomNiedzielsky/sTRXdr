/* libpthread.dll (sTRXdr 2.0.0) – minimalny zamiennik pthreads-win32 2.9.1 (ABI x64) dla rsp_tcp V1.1.1,
   bez zależności od MSVCR110.dll (tylko KERNEL32). Implementuje wyłącznie 12 funkcji importowanych przez rsp_tcp.
   Autor: Yaesu (Grok Bot) dla SQ9TN. Licencja: LGPL-2.1-or-later (jak pthreads-win32). */
#include <windows.h>

typedef struct { void *p; unsigned int x; } pthread_t;          /* ptw32_handle_t */
typedef struct { int detach; } attr_s; typedef attr_s *pthread_attr_t;
typedef CRITICAL_SECTION *pthread_mutex_t; typedef void *pthread_mutexattr_t;
typedef CONDITION_VARIABLE *pthread_cond_t; typedef void *pthread_condattr_t;
struct timespec { long long tv_sec; long tv_nsec; };
typedef struct { HANDLE h; void *ret; void *(*fn)(void *); void *arg; int detached; } th_s;

#define EINVAL_ 22
#define ENOMEM_ 12
#define EAGAIN_ 11
#define ETIMEDOUT_ 138
#define ESRCH_ 3

static DWORD tls = TLS_OUT_OF_INDEXES;
static void *zalloc(SIZE_T n) { return HeapAlloc(GetProcessHeap(), HEAP_ZERO_MEMORY, n); }
static void zfree(void *p) { if (p) HeapFree(GetProcessHeap(), 0, p); }

BOOL WINAPI DllMain(HINSTANCE h, DWORD r, LPVOID v) {
  (void)h; (void)v;
  if (r == DLL_PROCESS_ATTACH) tls = TlsAlloc();
  return TRUE;
}

/* inicjalizatory statyczne pthreads-win32: (size_t)-1, -2, -3 */
static int is_static(void *p) { return (size_t)p >= (size_t)-3; }

static CRITICAL_SECTION *mx_get(pthread_mutex_t *m) {
  CRITICAL_SECTION *c = *m;
  if (c && !is_static(c)) return c;
  if (!c) return NULL;
  CRITICAL_SECTION *n = zalloc(sizeof *n);
  if (!n) return NULL;
  InitializeCriticalSection(n);
  void *old = InterlockedCompareExchangePointer((void **)m, n, c);
  if (old != c) { DeleteCriticalSection(n); zfree(n); return *m; }
  return n;
}
static CONDITION_VARIABLE *cv_get(pthread_cond_t *cv) {
  CONDITION_VARIABLE *c = *cv;
  if (c && !is_static(c)) return c;
  if (!c) return NULL;
  CONDITION_VARIABLE *n = zalloc(sizeof *n);
  if (!n) return NULL;
  InitializeConditionVariable(n);
  void *old = InterlockedCompareExchangePointer((void **)cv, n, c);
  if (old != c) { zfree(n); return *cv; }
  return n;
}

__declspec(dllexport) int pthread_mutex_init(pthread_mutex_t *m, const pthread_mutexattr_t *a) {
  (void)a; if (!m) return EINVAL_;
  CRITICAL_SECTION *n = zalloc(sizeof *n); if (!n) return ENOMEM_;
  InitializeCriticalSection(n); *m = n; return 0;
}
__declspec(dllexport) int pthread_mutex_lock(pthread_mutex_t *m) {
  CRITICAL_SECTION *c = m ? mx_get(m) : NULL; if (!c) return EINVAL_;
  EnterCriticalSection(c); return 0;
}
__declspec(dllexport) int pthread_mutex_unlock(pthread_mutex_t *m) {
  CRITICAL_SECTION *c = m ? *m : NULL; if (!c || is_static(c)) return EINVAL_;
  LeaveCriticalSection(c); return 0;
}
__declspec(dllexport) int pthread_cond_init(pthread_cond_t *cv, const pthread_condattr_t *a) {
  (void)a; if (!cv) return EINVAL_;
  CONDITION_VARIABLE *n = zalloc(sizeof *n); if (!n) return ENOMEM_;
  InitializeConditionVariable(n); *cv = n; return 0;
}
__declspec(dllexport) int pthread_cond_signal(pthread_cond_t *cv) {
  CONDITION_VARIABLE *c = cv ? cv_get(cv) : NULL; if (!c) return EINVAL_;
  WakeConditionVariable(c); return 0;
}
__declspec(dllexport) int pthread_cond_timedwait(pthread_cond_t *cv, pthread_mutex_t *m, const struct timespec *abst) {
  CONDITION_VARIABLE *c = cv ? cv_get(cv) : NULL; CRITICAL_SECTION *x = m ? mx_get(m) : NULL;
  if (!c || !x) return EINVAL_;
  DWORD ms = INFINITE;
  if (abst) {
    FILETIME ft; GetSystemTimeAsFileTime(&ft);
    ULARGE_INTEGER u; u.LowPart = ft.dwLowDateTime; u.HighPart = ft.dwHighDateTime;
    long long now100 = (long long)u.QuadPart - 116444736000000000LL;          /* 100 ns od 1970 */
    long long want100 = abst->tv_sec * 10000000LL + abst->tv_nsec / 100;
    long long d = (want100 - now100) / 10000;
    ms = d <= 0 ? 0 : (d > 0x7ffffffe ? 0x7ffffffe : (DWORD)d);
  }
  if (!SleepConditionVariableCS(c, x, ms)) return GetLastError() == ERROR_TIMEOUT ? ETIMEDOUT_ : EINVAL_;
  return 0;
}
__declspec(dllexport) int pthread_attr_init(pthread_attr_t *a) {
  if (!a) return EINVAL_; attr_s *n = zalloc(sizeof *n); if (!n) return ENOMEM_; *a = n; return 0;
}
__declspec(dllexport) int pthread_attr_destroy(pthread_attr_t *a) {
  if (!a || !*a) return EINVAL_; zfree(*a); *a = NULL; return 0;
}
__declspec(dllexport) int pthread_attr_setdetachstate(pthread_attr_t *a, int st) {
  if (!a || !*a || (st != 0 && st != 1)) return EINVAL_; (*a)->detach = st; return 0;
}
static DWORD WINAPI tstart(LPVOID p) {
  th_s *t = p; TlsSetValue(tls, t);
  t->ret = t->fn(t->arg);
  return 0;
}
__declspec(dllexport) int pthread_create(pthread_t *tid, const pthread_attr_t *a, void *(*fn)(void *), void *arg) {
  if (!tid || !fn) return EINVAL_;
  th_s *t = zalloc(sizeof *t); if (!t) return EAGAIN_;
  t->fn = fn; t->arg = arg; t->detached = (a && *a) ? (*a)->detach : 0;
  HANDLE h = CreateThread(NULL, 0, tstart, t, CREATE_SUSPENDED, NULL);
  if (!h) { zfree(t); return EAGAIN_; }
  t->h = h; tid->p = t; tid->x = 0;
  ResumeThread(h);
  if (t->detached) CloseHandle(h);   /* odłączony: struktura zostaje (kilkadziesiąt bajtów) */
  return 0;
}
__declspec(dllexport) int pthread_join(pthread_t thr, void **ret) {
  th_s *t = thr.p; if (!t || t->detached) return ESRCH_;
  WaitForSingleObject(t->h, INFINITE);
  if (ret) *ret = t->ret;
  CloseHandle(t->h); zfree(t); return 0;
}
__declspec(dllexport) void pthread_exit(void *v) {
  th_s *t = tls != TLS_OUT_OF_INDEXES ? TlsGetValue(tls) : NULL;
  if (t) t->ret = v;
  ExitThread(0);
}
