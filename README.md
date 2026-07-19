# tcp-to-http

A from-scratch HTTP/1.1 server built on raw TCP sockets in Go. No `net/http` anywhere — the whole point was to find out what's underneath it.

## Why this exists

I followed boot.dev's [Build an HTTP server in Go](https://www.boot.dev/courses/learn-http-protocol-golang) course — chapter by chapter, one lesson per branch. I started it because HTTP felt like a stack of black boxes: curl does a thing, a server does a thing, bytes happen. This was my way of opening those boxes.

A line from Primeagen that stuck with me.

> My goal with this course is to dispel magic. Not the magic of discovering something new, the enjoyment of a new technology or programming language, the ability to see a problem from a new angle. No, magic that makes you feel like you just might not be capable enough. You are capable. 🧙

After grinding through request-line parsing, header deduplication, state machines, chunked encoding and a chunked passthrough to httpbin, HTTP stopped feeling like magic. It's just bytes on a socket, with rules.

## What this is

- A tiny HTTP/1.1 server written on top of `net.Listen` — no `net/http`, no `http.ServeMux`, no handlers from the standard library.
- Parses request line, headers (case-insensitive, with duplicates folded into comma-separated values), and body (Content-Length based).
- Writes status lines, headers, body — including `video/mp4` responses and a chunked-encoding proxy to httpbin with `X-Content-SHA256` / `X-Content-Length` trailers.
- Not a production server. It's a learning artifact; a few corners are deliberately uncut.

## Project layout

```
cmd/
  httpserver/    # the actual HTTP server
  tcplistener/   # raw listener that pretty-prints incoming requests
  udpsender/     # tiny CLI for piping stdin into a UDP socket
internal/
  headers/       # HTTP header parsing, case-insensitive storage
  request/       # state-machine request parser (init → headers → body → done)
  response/      # status-line + header writers, Writer wrapper
  server/        # accept loop + per-connection goroutine
```

## Try it

```bash
go run ./cmd/httpserver
```

Then in another terminal:

```bash
curl localhost:42069/                       # 200, a small HTML page
curl localhost:42069/yourproblem            # 400, "Your problem is not my problem"
curl localhost:42069/myproblem               # 500, "Woopsie, my bad"
curl localhost:42069/httpbin/get             # chunked passthrough of httpbin's response
```

Or open `http://localhost:42069/video` in a browser 🎬 — Add your own video in a newly-created assets folder and add a video named 'vim.mp4' in it to try this out! 

To watch the parser do its thing on raw bytes:

```bash
go run ./cmd/tcplistener        # terminal 1
curl localhost:42069/           # terminal 2 — see the parsed request printed in terminal 1
```

Each branch is a lesson snapshot. `git checkout chapter-N` to see where things stood at that point.

## Branches as lessons 🌳

| Branch | What it covers |
| --- | --- |
| `chapter-1` | String streams over TCP — getting a feel for what HTTP actually is on the wire |
| `chapter-2` | TCP vs UDP — listener + sender, sending messages between them |
| `chapter-3` | A raw TCP listener that prints parsed request lines |
| `chapter-4` | Parsing the request line (method, target, version) |
| `chapter-5` | Headers — case-insensitive storage, duplicate folding, token validation |
| `chapter-6` | Request body parsing via Content-Length |
| `chapter-7` | Response writer refactor + functional HTTP server using the internals |
| `chapter-8` | Chunked transfer encoding, with a passthrough to httpbin |
| `chapter-9` / `master` | Binary data (`/video`), and the rough edges that come with it |

## Some bugs I found in my own code 🐛

Kept these in because they were the lessons that actually stuck.

- **The empty `/yourproblem` reply.** The handler-error path returned early, before any status line or headers were written to the connection. curl saw an empty response and asked no further questions. Fixed by letting the error path fall through to the shared response-write logic.
- **The missing CRLF after headers.** `WriteHeaders` wrote each `Name: Value\r\n` but never the terminating blank `\r\n`. Text responses masked it because lenient parsers muddled through; `/video` blew up immediately because the browser started reading MP4 bytes as header lines. Temporarily patched in `main.go` (every caller writes `"\r\n"` before the body) — the real fix belongs inside `WriteHeaders`.
- **The 1024-byte buffer.** `RequestFromReader` uses a fixed-size read buffer with a TODO next to it. Larger reads would overflow it. Still a TODO.

## Built AI-free

The Go in this repo is mine — debugged, broken, fixed, broken again, by me, the long way. The one exception is this README(you would do the same). Look ma, all hands! (well, almost). 🪄