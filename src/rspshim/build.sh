#!/bin/sh
# zamiennik libpthread.dll dla rsp_tcp (bez MSVCR110) – wynik: rspshim/libpthread.dll
cd "$(dirname "$0")" && x86_64-w64-mingw32-gcc -O2 -shared -nostdlib -Wall -Wno-misleading-indentation -o libpthread.dll pthread_shim.c -lkernel32 \
  -Wl,-e,DllMain -Wl,--dynamicbase,--high-entropy-va,--nxcompat -Wl,--no-insert-timestamp -s
