# Local R0 CLI

See the [C38 operational guide](../../dev/nexora/README.r0-pilot.md) for the exact
image, owner authorization, private settings, initial disabled grants, retained
verification, risks and recovery limits.

`r0-pilot serve <private-settings> <uz|en|ja|ru>` opens a private Darwin ARM64
Unix listener and reports socket/generation. It starts closed for new admission.
An explicit scoped admin decision is required; a UI label is not permission.

`r0-pilot call <socket> <request-file> <locale>` sends exactly one bounded Issue,
Create or Lookup request. Machine codes/IDs stay locale-independent. Success means
confirmed non-dispatching state/evidence within the admitted custody class;
Unknown must be reconciled using the same token, without automatic retries.

No HTTP, model, queue, Tool, shell, Workflow, background startup registration or
Virtual Office integration is supplied. The listener is stopped after inspection;
socket files and all evidence are preserved rather than automatically deleted.
