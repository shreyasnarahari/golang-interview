#include <errno.h>
#include <math.h>
#include <stdatomic.h>
#include <stdlib.h>
#include <string.h>

#include "lib.h"

struct stats {
	size_t count;
	double sum, max;
};

static atomic_long calls, live;

stats *stats_new(void) {
	stats *s = calloc(1, sizeof *s);
	atomic_fetch_add(&calls, 1);
	if (s)
		atomic_fetch_add(&live, 1);
	return s;
}

void stats_free(stats *s) {
	atomic_fetch_add(&calls, 1);
	atomic_fetch_sub(&live, 1);
	memset(s, 0xff, sizeof *s); // whoever uses it afterwards gets nonsense
	free(s);
}

static int add(stats *s, double v) {
	if (!isfinite(v))
		return EDOM;
	if (s->count == 0 || v > s->max)
		s->max = v;
	s->sum += v;
	s->count++;
	return 0;
}

int stats_add(stats *s, double v) {
	atomic_fetch_add(&calls, 1);
	return add(s, v);
}

size_t stats_add_many(stats *s, const double *v, size_t n) {
	size_t i;
	atomic_fetch_add(&calls, 1);
	for (i = 0; i < n && add(s, v[i]) == 0; i++)
		;
	return i;
}

size_t stats_count(const stats *s) { atomic_fetch_add(&calls, 1); return s->count; }
double stats_mean(const stats *s) { atomic_fetch_add(&calls, 1); return s->count ? s->sum / s->count : 0; }
double stats_max(const stats *s) { atomic_fetch_add(&calls, 1); return s->max; }
long stats_calls(void) { return atomic_load(&calls); }
long stats_live(void) { return atomic_load(&live); }
