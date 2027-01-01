---
name: add-claim
description: Add a claim about Bible verses, from a quoted work, to the vault.
disable-model-invocation: true
argument-hint: "<quote, and its work if known>"
---

# Add a claim

Write only to `vault/claims/`, `vault/works/` and `docs/claims.md`.

The quote: $ARGUMENTS

1. Find the work it comes from in `scripts/fetch-work.sh`, and run `just fetch-work <url>` for
   each volume. If the work isn't listed, say so and stop.
2. Find the passage in `tmp/works`. If it isn't there, or says something different, show the
   closest one and go to step 6. If `vault/claims/` already has the claim from this work, show
   its note and go to step 6.
3. If the work has no note, write one, following `internal/model/work.schema.yaml`. Run
   `just wikidata <file>`, and fix the ID if it isn't found or is for something else.
4. Write the claim's note, following `internal/model/claim.schema.yaml`. Name it
   `city-of-god-16-4-babylon-means-confusion.md`, after the work, the place and the claim.
5. Run `just check` until it finds no problem.
6. Log the claim in `docs/claims.md` as added with any doubts, or as skipped with the reason.
7. Show the new lines.
8. Leave everything uncommitted.

Quote the downloaded text exactly, not the quote you were given, which may be from another
translation. Leave out footnote marks and verse numbers, and fix only scan errors. Keep to a
few sentences, enough to make sense alone, and highlight the claim.

Link every verse the passage quotes or is about, and nothing else. Link a run of verses as one,
such as `[[genesis-12#^v1|Genesis 12:1–3]]`.

If no tag in the schema fits the work, say which you would add, but don't add it.

Fill in `described_at_url` only with links you were given.
