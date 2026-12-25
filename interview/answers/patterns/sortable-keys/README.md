# Keys that sort like their values: answers

The code is in [`sortkey.go`](sortkey.go).

**What they look at:** three ideas. Numbers in big-endian, with the sign turned over. Strings need an end, and that end has to sort before everything that a longer string can have at this place. And you have to *prove* the order, which is done best with a random comparison against the values themselves.

**The usual mistakes:** a length in front of the string, so "b" comes before "aa". A 0 as the end, without escaping the zeros inside. `strconv.Itoa`, so 10 comes before 9. Negative floats in the wrong order.

## The three questions

1. Turn over all bits of this column, including its tag and its end. Then its order is reversed, and the others stay as they are. The reader has to know which columns are meant, so that belongs to the definition of the index.
2. The range from `Encode("Berlin", int64(31))` up to the end of all keys that begin with `Encode("Berlin")`. That end is the same key with its last byte increased by one. Works because of rule 3. An index by (city, age) does not help for "older than 30" alone.
3. Yes, if small numbers get short encodings and the length is a part of the order: a first byte that says how many bytes follow, more for larger numbers, and for negative ones the other way round. SQLite4 and CockroachDB do something like that. It saves a lot if the ids are small, and costs time when encoding.
