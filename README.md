# UASyan

> **UASyan** — *User Agent Server you actually need*

Minimalistic SIP UAS designed for testing call flows.  
It just answers SIP calls in a predefined way, nothing more, nothing less.

---

### Features

- Receives SIP calls out of the box
- Perfect for automated test environments
- Lightweight and minimal — no unnecessary logic
- Easy to run in Docker or Kubernetes

---

### Environment Variables

| Variable         | Description                             | Default |
|------------------|-----------------------------------------|---------|
| `LOG_LEVEL`      | Log level (DEBUG, INFO, WARNING, ERROR) | `INFO`  |
| `RTP_DEBUG`      |                                         | `false` |
| `SIP_DEBUG`      |                                         | `false` |
| `RTP_PORT_START` | RTP listening port start                | `7000`  |
| `RTP_PORT_END`   | RTP listening port end                  | `8000`  |
| `BIND_PORT`      | SIP listening port                      | `5060`  |
| `EXTERNAL_HOST`  | External IP address or hostname         |         |

### RUN

```bash
docker run --rm -e EXTERNAL_HOST=127.0.0.1 -p 5060:5060/udp -p 7000-8000:7000-8000/udp ghcr.io/braams/uasyan:latest
```

### Predefined Call Flows

| Destination suffix | Description                                             |
|--------------------|---------------------------------------------------------|
| `180200`           | Ringing fot 5 sec, answer, playback                     |
| `183200`           | Progress with ringback tone for 5 sec, answer, playback |
| `486`              | Reject with `Busy here`                                 |
| `500`              | Reject with `Internal Server Error` and `Reason` header |
| default            | Answer immediately, media echo                          |
