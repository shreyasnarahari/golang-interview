#ifndef LIB_H
#define LIB_H

#include <stddef.h>

// The C library. It is given, and you cannot change it. It knows nothing about threads: two
// calls for the same object must not overlap.

typedef struct stats stats;

// stats_new returns a new object, or NULL and sets errno.
stats *stats_new(void);

// stats_free frees it. Each object must be freed exactly once.
void stats_free(stats *s);

// stats_add adds one value. It returns 0, or an error number if the value is not finite. In
// that case, nothing is added.
int stats_add(stats *s, double value);

// stats_add_many adds n values. It stops at the first one that is not finite, and returns how
// many it has added.
size_t stats_add_many(stats *s, const double *values, size_t n);

size_t stats_count(const stats *s);
double stats_mean(const stats *s); // 0 if there are no values
double stats_max(const stats *s);  // 0 if there are no values

// For the tests: how many calls there were, and how many objects exist.
long stats_calls(void);
long stats_live(void);

#endif
