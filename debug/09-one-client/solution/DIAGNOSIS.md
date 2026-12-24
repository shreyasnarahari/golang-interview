# Diagnosis

## Root cause

`ReadString('\n')` reads until it finds a newline, and keeps everything until then in memory. The client decides when there is a newline. One that never sends it makes the server collect data without a limit. The size of the input is under the control of somebody else, and the program puts no bound on it.

The access log shows nothing, because a line is logged when it has been read.

## Evidence

- `show` sends 200 MiB without a newline over a single connection, and the server has about that much in use.
- The heap profile names `bufio.(*Reader).collectFragments` and `strings.(*Builder).grow`, below `ReadString`.
- With a newline after each MiB, the memory stays constant. The number of bytes does not matter, only the distance between two newlines.

## Why this fix is enough

`ReadSlice` works inside the reader's own buffer. When the buffer is full and has no newline, it returns `ErrBufferFull` and does not grow. So each connection needs 64 KiB for reading, whatever the client does, and the limit of the protocol is the size of the buffer. After the error, the connection has to be closed. The rest of the long line is still on its way and would be read as commands.

`bufio.Scanner` with `Buffer(nil, maxLine)` has the same effect. It reports the problem only through `Err`, which is easily forgotten, and then the client is cut off without a message.

A limit for a line is not a limit for a client. One that opens a connection and sends nothing still occupies it, so a server on the open network also needs a read deadline and a maximum number of connections.
