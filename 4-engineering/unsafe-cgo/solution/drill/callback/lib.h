#ifndef LIB_H
#define LIB_H

#include <stddef.h>
#include <stdint.h>

// The C library. It is given.

struct part {
	const uint8_t *data;
	size_t length;
};

// sum adds up the bytes of n parts.
uint64_t sum(const struct part *parts, size_t n);

// visit calls f for each number from 0 to n-1, until f returns 0. It passes user on.
typedef int (*visitor)(int i, uintptr_t user);
void visit(int n, visitor f, uintptr_t user);

// Calls visit with a function that is written in Go.
void visit_go(int n, uintptr_t user);

#endif
