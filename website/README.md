# Singularity documentation site

Use Node.js 24 and npm. From this directory:

```sh
npm ci
npm run dev
```

Open the local URL printed by Next.js. To make a production build:

```sh
npm run build
```

Serve `out/` from the root of a static web host. The exported documentation
uses plain HTML for its content and client-side JavaScript for copy buttons.

The Downloads section links to GitHub release assets by default. To bundle
the downloads with a local export, run this command from the repository root
before building the site:

```sh
python packaging/build-installers.py --version v0.1.0-alpha.1 --output website/public/downloads
```

This build step requires Go and Python for the maintainer. Visitors download
prebuilt installers. When all six archives and the checksum file are present,
the static export includes them and links to its own local copies.

To publish the download assets on GitHub, run the **Publish alpha installers**
workflow from the default branch with the alpha tag as input. The tag must
exist on GitHub and both the Tests and CLI Playground workflows must have
passed for its commit.
