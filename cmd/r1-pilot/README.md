# R1 local pilot CLI

`r1-pilot serve SETTINGS LOCALE` starts closed and emits the new generation.
The retained socket is `r1-GENERATION.sock` under the private configured socket
root. A current authenticated owner-admin must explicitly open that generation.
`r1-pilot call SOCKET REQUEST_FILE LOCALE` accepts only the exact version-1
Issue/Execute/Lookup/Cancel request codec. Locales: uz, en, ja, ru. Exit 0 and a
complete JSON response with code OK are required for success. UNKNOWN never
means safe redispatch. Ctrl-C/SIGTERM cancels the local service context; it does
not prove provider termination. No socket or evidence is automatically deleted.

The CLI reads only the explicitly supplied settings/request file. It does not
choose models, endpoints, grants, credentials or next actions from model text.
See the R1-M1 execution contract for current authority and qualification gates.
