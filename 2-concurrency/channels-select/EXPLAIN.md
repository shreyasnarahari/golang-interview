# Explain: channels and select

Answer in writing, without the notes. Then compare with [solution/EXPLAIN.md](solution/EXPLAIN.md).

Score each answer: **0** wrong or missing, **1** right but without the reason, **2** right with the reason. You are done at 8 of 10.

1. A loop selects over `ctx.Done()` and `work`. After the cancellation it still handles a few more items. Why, and how do you prevent it if it matters?
2. Why does setting a channel variable to nil help when you merge two channels? What happens without it?
3. When is it wrong to close the input channel in order to stop a worker?
4. `Add` sends to a channel with a buffer of 100, and returns true. `Close` stops the loop with a separate channel. Which promise is broken, and how do you keep it?
5. Your colleague protects a map with a goroutine that receives requests from a channel and answers on another one. When would you suggest a mutex, and when would you keep the goroutine?
