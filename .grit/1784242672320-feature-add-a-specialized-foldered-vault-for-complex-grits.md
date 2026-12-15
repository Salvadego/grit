---
id: 1784242672320
status: open
tags: [v1.2.0]
relations: [1776783742847:child]
---
# feature: add a specialized foldered vault for complex grits

Currently the grit folder holds everything, even if those things should not
relate to other grits at all...

For more complex grits where they would also be the parent of really large
tasks then grit should allow the user to organize that in a separate vault from
.grit.

idea:

```bash
grit init --vault runtime
```

search on all grit-vault-* ?
```bash
./grit-vault-runtime/
    .active
    ./101231/grit.md
    ./101231/assets/something.png
    ./101233/grit.md
    ./101233/assets/something.png
```

