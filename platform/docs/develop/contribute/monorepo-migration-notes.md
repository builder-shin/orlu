---
title: "Monorepo migration notes"
sidebar_position: 2
---

If you are transitioning from the non-monorepo ``orlu-server`` to the monorepo, the easiest way to do so is to move the old orlu server folder to something like ``orlu-server-old`` then re-clone orlu-server.
Then:

1. Copy over your old config

    ```sh
    cd server
    cp ../../orlu-server-old/config/config.json ./config/
    ```

1. Copy over your developer config override

    ```sh
    cd server
    cp ../../orlu-server-old/config.override.mk ./
    ```

1. Update your development Docker containers for the new location of the server folder:

    ```sh
    cd server
    make update-docker
    ```
