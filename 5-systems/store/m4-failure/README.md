# M4: prove it

M3 says that no acknowledged write is lost. So far, you have the word of a test suite that somebody else wrote. Now you build the evidence yourself.

## 1. A file system that forgets: [`faultfs/`](faultfs/faultfs.go)

After `kill -9`, the kernel still writes its cached pages to the disk. So a store that never calls `fsync` passes every test that kills its process. Only a power loss shows the difference, and you cannot have one in a test. Hence a file system in memory that keeps two versions of everything: what a reader sees, and what is on the disk.

```bash
make try U=m4-failure/faultfs
```

The tests check that your fake is *bad enough*: with many seeds, everything that can happen to unsynced data has to happen. A fake that always loses everything is too kind, because then nobody has to recognise half a record.

## 2. The evidence: [`evidence/`](evidence/evidence_test.go)

Write tests that use your fake, and tests that kill the real process. [`harness/process`](../harness/process/process.go) starts and kills it, and [`harness/client`](../harness/client/client.go) talks to it.

```bash
make try U=m4-failure/evidence           # against the reference, six broken versions, and your own store
make tests U=m4-failure/evidence HINTS=1 # says what is wrong with the versions that survive
```

What your tests need:

- **A model of what you know.** After a write that returned no error, a key has one possible value. After an error, or without an answer, it has several. After a restart, one of them is there, and from then on you know which one.
- **Faults at every moment.** Count the operations of a scenario, and then let the power fail at each one. Two failures in a row are a case of their own: the power fails again while the store recovers.
- **A seed in every message.** A failure that you cannot repeat is only a rumour. The real process is different every time, so there the seed gives you the plan and not the result.
- **Proof that something was tried.** A test that kills the process before the first write is always green.

Put helpers into files of their own. Do not import the reference from `solution/`.

## The gate

```bash
make store-crash MINE=1
```

That sets `STORE_LOSSES=1000` and `STORE_KILLS=200`. Let your tests read these variables, and use small numbers without them.

- All six broken versions are rejected.
- 1,000 simulated power losses and 200 kills lose no acknowledged write.
- Each failure prints a seed.

Before you believe your own green result, break your store in a way that is not among the six, and see what happens. One of the authors' versions had a mistake that needed two failures in a row, in a certain order. The first three versions of the tests did not find it. The reason was not that the case was missing: it was tried 48 times, but with only six different seeds.
