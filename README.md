<p align="right"><b>English</b> | <a href="README-ru.md">Русский</a></p>

# Computer Networks (2019)

![CI](https://github.com/apkuznetsov/computer-networks-2019/actions/workflows/ci.yml/badge.svg?branch=main) ![Live demo](https://img.shields.io/badge/Live%20demo-browser%20workshop-blue?logo=githubpages&logoColor=white) ![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go) ![.NET 10](https://img.shields.io/badge/dotnet-10.0--windows-512BD4?logo=dotnet) ![Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue)

🌐 **[Interactive browser workshop](https://apkuznetsov.github.io/computer-networks-2019/)** —
the TLV and TFTP codecs (Go), the crawler's parsing engine (Java, compiled with TeaVM) and the
SMTP/MIME + FTP/LIST labs (the WinForms class libraries running as Blazor WASM) all execute in
your browser from these very sources; nothing is re-implemented for the page.

A collection of ten network-programming projects in Go, Java, and C#, written for a
university computer-networks course. Protocols are implemented by hand wherever that was
the point: TCP/UDP socket lifecycle, TFTP packet codecs, TLV framing, an HTTP crawl,
a REST key-value service with a transaction log, and two Windows desktop clients (FTP, SMTP).

**Why it exists:** each directory is a self-contained lab exercise — a good place to see how
the same protocol concepts are expressed in three ecosystems, and how a Go HTTP service with
an append-only transaction log fits together in roughly 150 lines.

## Project structure

| Directory | Stack | Contents | Check |
|---|---|---|---|
| `tcp-client-and-server/` | Go | numbered exercises `01`–`09`: bind/listen/accept, connect, timeouts, abort, deadlines, heartbeat, reassembling payloads from small reads, `io.TeeReader`/`MultiWriter` | `go test ./tcp-client-and-server/...` (the exercises compile as package functions; no test files) |
| `tcp-proxy/` | Go | bidirectional TCP relay — `Proxy(sourceAddr, destAddr)` | `go test ./tcp-proxy/...` |
| `udp-client-and-server/` | Go | UDP echo server with context shutdown; client tests incl. multiple concurrent senders | `go test ./udp-client-and-server/...` |
| `tftp-client-and-server/` | Go | TFTP server: RRQ/ACK/DATA/ERR packet marshalling, checksum, per-packet lock-step with retries | `go test ./tftp-client-and-server/...`; run: `cd tftp-client-and-server && go run ./cmd/tftp-server -a 127.0.0.1:6969 -p <file>` |
| `tlv-client-and-server/` | Go | TLV framing with two payload flavors (string/binary) behind one interface, exercised as client↔server round-trips over a live connection | `go test ./tlv-client-and-server/...` |
| `http-clients/` | Go | ten numbered HTTP demos-as-tests: HEAD + `Date`, non-blocking request, POST JSON, multipart with attachments, response-header handler, dynamic routing, middleware chain (incl. a TRACE guard), timeout middleware, mux table test | `go test ./http-clients/...` |
| `kv-store-service/` | Go | REST key-value store (gorilla/mux) with an append-only transaction log replayed on startup | `go test -race ./kv-store-service/...` + curl below |
| `http-client-web-crawler/` | Java | Swing web crawler: fetches a page, parses links/titles, lists which remote servers the start site's pages reference | `javac -d out http-client-web-crawler/src/webcrawler/*.java` |
| `ftp-client/` | C# / WinForms | FTP directory-tree browser (host/user/password from the UI) | `dotnet build computer-networks-2019.slnx` |
| `smtp-client/` | C# / WinForms | SMTP sender: multiple recipients, file attachment, authenticated against the chosen provider | same solution build |

A root `go.work` ties the seven Go modules together (Go 1.27+). Note that in workspace mode a
bare `go test ./...` from the repo root does not work — the root is not itself a module — so use
the directory prefixes above, or run the command inside a module. `lib/` holds the network-free
class libraries extracted from the C# clients, `demo/` the browser workshop behind the live demo:
a Go→WASM codec binding, a Blazor WASM app (`demo/blazor`), and a TeaVM build of the crawler's
parser with a byte-for-byte JVM golden self-test (`demo/crawler-java`). The `pages` workflow
publishes all three to GitHub Pages.

## Quickstart

Prerequisites: **Go 1.27+**, a **JDK** (verified with JDK 26), and the **.NET 10 SDK** for the C# clients.

```console
# all Go exercises and tests, from the repo root
go test -count=1 \
  ./tcp-client-and-server/... ./tcp-proxy/... ./udp-client-and-server/... \
  ./tftp-client-and-server/... ./tlv-client-and-server/... \
  ./http-clients/... ./kv-store-service/...
```

Java crawler (GUI app — needs a display):

```console
cd http-client-web-crawler
javac -d out src/webcrawler/*.java
java -cp out webcrawler.WebcrawlerAppRunner
```

C# clients: they **run on Windows** (WinForms); with `EnableWindowsTargeting=true` set in the
project files they **build on any OS**. Leftovers from the original .NET Framework projects
(App.config, AssemblyInfo, unused Settings/Resources) were dropped during the .NET 10 port;
the UI text is in Russian.

## Example run — kv-store-service

```console
$ cd kv-store-service && go run .
... 0 events replayed                  # starts on :8080

$ curl -i -X PUT --data 'value-42' localhost:8080/v1/answer
HTTP/1.1 201 Created

$ curl localhost:8080/v1/answer
value-42

$ curl -i localhost:8080/v1/missing
HTTP/1.1 404 Not Found
```

Every mutation is appended to `transactions.log` and replayed into memory on startup.

| Route | Method | Behaviour | Auth required |
|---|---|---|---|
| `/v1/{key}` | `GET` | returns the stored value, 404 if absent | none |
| `/v1/{key}` | `PUT` | stores the request body as the value, 201 | none |
| `/v1/{key}` | `DELETE` | removes the key, 200 | none |
| `/v1`, other methods | — | 405 Not Allowed | none |

```mermaid
flowchart LR
  C[client] --> M[logging middleware] --> R[gorilla/mux router]
  R --> H[GET / PUT / DELETE handlers]
  H --> S[(in-memory map<br/>guarded by mutex)]
  H --> L[transaction logger]
  L --> F[(transactions.log)]
  F -. replay on startup .-> S
```

## License

Released under the [Apache-2.0](LICENSE). The original Russian task statements are kept in
[README-ru.md](README-ru.md).
