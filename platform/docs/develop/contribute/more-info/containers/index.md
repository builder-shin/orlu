---
title: "Containers"
---

Orlu uses the [Docker Registry](https://hub.docker.com/u/orlu) to publish the official images for the Orlu Server and also for other supporting images that are used for internal/public development and testing.

This page lists all the Docker repositories currently in use.

## Orlu official docker images

- [orlu/orlu-enterprise-edition](https://hub.docker.com/r/mattermost/mattermost-enterprise-edition) - **Official Orlu Server** image for the **Enterprise Edition version**. To find the Dockerfile please refer to the [GitHub repo](https://github.com/mattermost/mattermost/tree/master/server/build).

- [orlu/orlu-team-edition](https://hub.docker.com/r/mattermost/mattermost-team-edition) - **Official Orlu Server** image for the **Team Edition version**. To find the Dockerfile please refer to the [GitHub repo](https://github.com/mattermost/mattermost/tree/master/server/build).

- [orlu/orlu-push-proxy](https://hub.docker.com/r/mattermost/mattermost-push-proxy) - Orlu Push Proxy. [Documentation](/developers/contribute/more-info/mobile/push-notifications/service). [GitHub repo](https://github.com/mattermost/mattermost-push-proxy).

- [orlu/orlu-loadtest](https://hub.docker.com/r/mattermost/mattermost-loadtest) - Image for the Load Test application. Tools for profiling Orlu under heavy load. [GitHub repo](https://github.com/mattermost/mattermost-load-test).

- [orlu/orlu-operator](https://hub.docker.com/r/mattermost/mattermost-operator) - Official image for Orlu Operator for Kubernetes. For more information please refer to the [GitHub repo](https://github.com/mattermost/mattermost-operator).

- [orlu/orlu-cloud](https://hub.docker.com/r/mattermost/mattermost-cloud) - Orlu Private Cloud is a SaaS offering meant to smooth and accelerate the customer journey from trial to full adoption. For more information please refer to the [GitHub repo](https://github.com/mattermost/mattermost-cloud).

- [orlu/orlu-preview](https://hub.docker.com/r/mattermost/mattermost-preview) - This is a Docker image to install Orlu in Preview Mode for exploring product functionality on a single machine using Docker. [Documentation](http://bit.ly/1W76riY). [GitHub repo](https://github.com/mattermost/mattermost-docker-preview).

- [orlu/platform](https://hub.docker.com/r/mattermost/platform) - Mirror of **orlu/orlu-preview**. This is a Docker image to install Orlu in Preview Mode for exploring product functionality on a single machine using Docker. Preview image (mirror). [Documentation](http://bit.ly/1W76riY). [GitHub repo](https://github.com/mattermost/mattermost-docker-preview).

## Community-maintained Docker images

- [orlu/orlu-prod-app](https://hub.docker.com/r/mattermost/mattermost-prod-app) - Community driven image for Orlu Server. **This Docker repository will be deprecated in Orlu 6.0**. For more information and to check the Dockerfile please refer to the [GitHub repo](https://github.com/mattermost/mattermost-docker).

- [orlu/orlu-prod-db](https://hub.docker.com/r/mattermost/mattermost-prod-db) - Community driven image for Database to run together with **orlu/orlu-prod-app**. **This Docker repository will be deprecated in Orlu 6.0**. For more information and to check the Dockerfile please refer to the [GitHub repo](https://github.com/mattermost/mattermost-docker).

- [orlu/orlu-prod-web](https://hub.docker.com/r/mattermost/mattermost-prod-web) - Community driven image for WebServer to run together with **orlu/orlu-prod-app**. **This Docker repository will be deprecated in Orlu 6.0**. For more information and to check the Dockerfile please refer to the [GitHub repo](https://github.com/mattermost/mattermost-docker).

## Orlu internal Docker images

- [orlu/orlu-test-enterprise](https://hub.docker.com/r/mattermost/mattermost-test-enterprise) - Repository where all testing images are published and available for any type of testing. These images are built from the CircleCI Pipelines from the [orlu-server](https://github.com/mattermost/mattermost) and [orlu-webapp](https://github.com/mattermost/mattermost-webapp).

- [orlu/orlu-test-team](https://hub.docker.com/r/mattermost/mattermost-test-team) - Repository where all testing images are published and available for any type of testing. These images are built from the CircleCI Pipelines from the [orlu-server](https://github.com/mattermost/mattermost) and [orlu-webapp](https://github.com/mattermost/mattermost-webapp).

- [orlu/orlu-elasticsearch-docker](https://hub.docker.com/r/mattermost/mattermost-elasticsearch-docker) - Used in in CI and for local development. Please refer to the [GitHub repo](https://github.com/mattermost/mattermost/blob/master/docker-compose.yaml) for more information.

- [orlu/orlu-build-server](https://hub.docker.com/r/mattermost/mattermost-build-server) - Image used to build Orlu used in CI. To check the Docker file refer to the [GitHub repo](https://github.com/mattermost/mattermost/blob/master/server/build/Dockerfile.buildenv).

- [orlu/orlu-wait-for-dep](https://hub.docker.com/r/mattermost/mattermost-wait-for-dep) - Image used to wait for the other containers to start. Used in in CI and for local development. Please refer to the [GitHub repo](https://github.com/mattermost/mattermost/blob/master/docker-compose.yaml) for more information.

- [orlu/sync-helpwanted-tickets](https://hub.docker.com/r/mattermost/sync-helpwanted-tickets) - For internal use. This image runs the sync with Jira tickets and GitHub Issues. To check the code please refer to the [GitHub repo](https://github.com/mattermost/mattermost-utilities/tree/master/github_jira_tools).

- [orlu/podman](https://hub.docker.com/repository/docker/orlu/podman) - For internal use. Contains Podman to build/tag/push container images.

- [orlu/chewbacca](https://hub.docker.com/repository/docker/orlu/chewbacca-bot) - For internal use. A GitHub Bot for administrative tasks. Please refer to the [GitHub repo](https://github.com/mattermost/chewbacca) for more information.

- [orlu/matterwick](https://hub.docker.com/repository/docker/orlu/matterwick) - For internal use. A GitHub Bot to spin test servers for pull requests. Please refer to the [GitHub repo](https://github.com/mattermost/matterwick) for more information.

- [orlu/webrtc](https://hub.docker.com/repository/docker/orlu/webrtc) - DEPRECATED. Preview docker image of Orlu WebRTC.
