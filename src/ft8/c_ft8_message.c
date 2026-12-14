#ifdef _WIN32
#include <string.h>
static char* s710_stpcpy(char* d, const char* s){ size_t n=strlen(s); memcpy(d,s,n+1); return d+n; }
#define stpcpy s710_stpcpy
#endif
#include "lib/ft8/message.c"
