# Issue tracker

Track each feature under `.scratch/<feature-slug>/`. Save the spec as
`spec.md` and each ticket as `issues/<NN>-<slug>.md`, starting at `01`.
Record triage in a `Status:` line near the top of the ticket. Use the values
in `triage-labels.md`. Append discussion under `## Comments`.

When publishing, create the appropriate file and its parent directories.
When fetching, use the supplied path or the ticket number within the feature.

## Wayfinding

Keep the map in `.scratch/<effort>/map.md` with Notes, Decisions-so-far,
and Fog sections. Keep child tickets in `issues/` using the same numbering
convention. Record the question in the body and use a `Type:` line with
`research`, `prototype`, `grilling`, or `task`.

Use `Blocked by: NN, NN` to list prerequisites. A ticket is unblocked when
each prerequisite has `Status: resolved`. Take the lowest-numbered open,
unblocked, unclaimed ticket and save `Status: claimed` before starting.
On resolution, append `## Answer`, set `Status: resolved`, and add a short
summary and a link to the map's Decisions-so-far section.
