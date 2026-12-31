---
title: HTTP API
description: Every HTTP endpoint of the Mikoshi server.
editUrl: false
---

<!-- Generated from internal/server by "make generate". Do not edit. -->

## GET /healthz

Reports that the server is up. Used by the hosting platform.

Example response:

```json
{
  "status": "ok"
}
```

## GET /version

Returns the version and commit of the running server.

Example response:

```json
{
  "version": "1.2.3",
  "commit": "0123456789abcdef0123456789abcdef01234567"
}
```

## GET /api/connect

Opens the WebSocket that keeps a machine online.

The request must carry the token of the machine in one `Authorization: Bearer`
header. Any other place is ignored, because addresses end up in logs. Outside
your own machine, always connect over TLS.

| Status | Meaning |
| --- | --- |
| 101 | The machine is online. |
| 400 | The token is valid, but the WebSocket request is malformed. |
| 401 | The token is missing, unknown or revoked. The response does not say which. |
| 403 | The request comes from a web page of another site. |
| 426 | The token is valid, but the request does not open a WebSocket. |
| 503 | The server is stopping, or cannot check the token. Try again later. |

Both sides then exchange the messages of the [protocol](../protocol/). The server
says `hello`, stores the questions and what follows them, and
[delivers them](../protocol/#delivery). It checks the team of a `status`, but
does nothing with it yet.

A machine belongs to a person, and one connection serves all their teams. Each
message that names a team is refused unless the person is in it at that moment.

Every 30 seconds, the server sends a ping, waits at most 10 seconds for a sign of
life, and checks the token again. A machine that disappears is therefore offline
after 40 seconds at most, unless the server is still busy with the messages that
it sent before. It has up to 42 more seconds while a large message is on its way to
it, which is enough at 8 KiB per second. A machine has one connection at a time: a
new one replaces the previous one.

When the server decides to close the connection, it gives one of these codes. A
machine that is silent, too slow to read, or that breaks the rules of WebSocket
is cut off without one of them.

| Code | Meaning |
| --- | --- |
| 1001 | The server is stopping. Connect again later. |
| 1009 | A message is over the maximum size. |
| 1013 | The token could not be checked for 2 minutes, or a message could not be checked. Connect again later. |
| 4401 | The token was revoked. Connecting again is useless. |
| 4409 | The same machine opened another connection. |
| 4426 | The version of the protocol is not supported. |

## GET /api/teams

Lists the teams of the owner of a machine.

The request must carry the token of the machine, like
[GET /api/connect](#get-apiconnect). It answers 401 when the token is missing,
unknown or revoked, and 503 when the server cannot read the database.

Two teams can have the same name, so only the ID identifies one.

Example response:

```json
{
  "teams": [
    {
      "id": "0197a3c2-8d40-7f16-b7c5-2e9f4a6b8d03",
      "name": "Payments"
    }
  ]
}
```
