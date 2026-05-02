### Type of sliding window protocol
- Sliding window log--Store exact timestamp for every request and remove old one on each hit
- Sliding window counter--divide time into fixed bucket and make some refercne between old bucket and new bucket it is an approximation trick used when memory is tight at massive scale(lol you are not at google so ignore it)
- Fixed window counter--not sliding just reset at every second.not continuous.Fixed Window is the naive version with a known exploit: client sends 100 requests at 11:59 and 100 at 12:00 gets 200 through in 2 seconds

### Good design approach for function implementation

1-Does this function have one job?
2-Are there dependencies that don’t belong?
3-Can I reuse this elsewhere unchanged?
4-Can I test this without setting up the whole system?
5-Am I mixing logic + execution control?

## Architecture
[HTTP Request]
      ↓
[Middleware]
      ↓
[RateLimiter Service]
      ↓
[Sharded Store]
      ↓
[TokenBucket per key]
