#include "lib.h"
#include "_cgo_export.h"

uint64_t sum(const struct part *parts, size_t n) {
	uint64_t s = 0;
	for (size_t i = 0; i < n; i++)
		for (size_t j = 0; j < parts[i].length; j++)
			s += parts[i].data[j];
	return s;
}

void visit(int n, visitor f, uintptr_t user) {
	for (int i = 0; i < n; i++)
		if (!f(i, user))
			return;
}

void visit_go(int n, uintptr_t user) {
	visit(n, goVisit, user);
}
