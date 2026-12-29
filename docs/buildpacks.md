# Building Containers with Buildpacks

`scw container deploy` builds Serverless Container images from a Dockerfile. The buildpacks support was removed from the command to keep the CLI lightweight; you can still build images from source with the [pack CLI](https://buildpacks.io/docs/tools/pack/) and deploy them with `scw`.

## Requirements

- [pack](https://buildpacks.io/docs/tools/pack/) installed and in your `PATH`
- Docker running locally
- `scw` configured (`scw init`)
- `jq` for the commands below

## Build and deploy

Set the application name, region and builder:

```bash
NAME=app-foo
REGION=fr-par
BUILDER=paketobuildpacks/builder-jammy-base:latest
```

Create the Serverless Container namespace and the Container Registry namespace once:

```bash
NAMESPACE_ID=$(scw container namespace create name=$NAME region=$REGION -w -o json | jq -r .id)
ENDPOINT=$(scw registry namespace create name=$NAME region=$REGION -o json | jq -r .endpoint)
```

If the namespaces already exist, reuse their ID and endpoint instead (see `scw container namespace list` and `scw registry namespace list`).

Log Docker in to the registry:

```bash
scw registry login region=$REGION
```

You can also run `scw registry install-docker-helper` once instead; Docker and `pack` will then use the CLI credentials automatically.

Build and push the image:

```bash
pack build $ENDPOINT/$NAME:latest \
  --path . \
  --builder $BUILDER \
  --trust-builder \
  --publish
```

`--publish` pushes the image directly to the registry. Without `--publish`, `pack` builds the image into your local Docker daemon and you can push it with `docker push $ENDPOINT/$NAME:latest`.

Create the Serverless Container and wait for it to be ready:

```bash
scw container container create \
  namespace-id=$NAMESPACE_ID \
  name=$NAME \
  image=$ENDPOINT/$NAME:latest \
  port=8080 \
  -w
```

The public endpoint is shown in the command output.

## Deploying a new build

Rebuild and push the same tag, then redeploy the existing container:

```bash
pack build $ENDPOINT/$NAME:latest \
  --path . \
  --builder $BUILDER \
  --trust-builder \
  --publish
scw container container redeploy <container-id> -w
```

## Options

The buildpack arguments previously accepted by `scw container deploy` map to `pack build` options:

| `scw container deploy` | `pack build`                              |
|------------------------|-------------------------------------------|
| `build-source`         | `--path`                                  |
| `builder`              | `--builder`                               |
| `run-image`            | `--run-image`                             |
| `cache=false`          | `--clear-cache`                           |
| `platform`             | `--platform`                              |
| `force-builder`        | use `pack build` directly instead         |

The `builder` default was `paketobuildpacks/builder-jammy-base:latest`.
