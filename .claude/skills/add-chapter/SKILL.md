---
name: add-chapter
description: Add a Bible chapter to the vault.
disable-model-invocation: true
argument-hint: "<book>-<chapter>"
---

# Add a chapter

Add the chapter $ARGUMENTS by following `agent/conventions.md`, which explains each step.

```
add-chapter <book>-<chapter>

1. read      agent/conventions.md
2. gather    just import <chapter>            tool
3. decide    agent/decisions/<chapter>.yaml   Claude
4. write     just write <chapter>             tool
5. check     just check                       tool
6. report    agent/reports/<chapter>.md       Claude
```

Leave everything uncommitted, and show the user each conflict as the report has it.
