# archdoc for Bitbucket Pipelines

A pipe for the publish step: it checks nothing out, takes the record the generate step kept as an
artifact (`.archdoc/record.json`), and sends it to archdoc with the token Bitbucket made for this step
(`BITBUCKET_STEP_OIDC_TOKEN`). The step names archdoc's audience under `oidc: audiences`, so the token
is good for archdoc alone. archdoc's setup page writes the whole `bitbucket-pipelines.yml`.

The image is built from the repository's root: `docker build -f ci/bitbucket/Dockerfile .` It runs
`ci/publish.sh`, the script every integration's publish runs. It is not published yet.

The same pipe, with `ARCHDOC_SEND: started`, in a step that runs in parallel with generate, tells archdoc
the pipeline started, so the project's page shows it before the record arrives. It sends no file and never
fails the pipeline. Bitbucket runs no step after a failed one, so archdoc learns of a failed generate only
when nothing arrives; its page says so after a while.
