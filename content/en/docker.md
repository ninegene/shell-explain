---
schema_version: 1
id: docker
title: docker
summary: Build and run programs in containers.
aliases: []
tags: [containers, developer, devops]
implementations: [upstream]
updated: 2026-12-06
popularity: 1
references:
  - https://docs.docker.com/reference/cli/docker/
  - https://manpages.ubuntu.com/manpages/resolute/man1/docker.1.html
---
## Common
### Overview
`docker` builds and runs containers: lightweight, isolated environments that hold a program with everything it needs. An image is the packaged recipe; a container is a running copy of it. The `docker` command is a client: it talks to a background service (the daemon), which on macOS runs inside a virtual machine that a tool such as Docker Desktop, Colima or Lima provides. If no daemon is running, most commands fail with a message that they cannot connect.

### Background
`docker` is the command of Docker, and its reference is on docs.docker.com. The tool tested here is Docker 29.9.2, with no daemon running, so the use cases and examples that need one (`docker run`, `docker ps`, `docker build`) are reviewed only. No example on this page calls a cloud service: the executed one reads the client's settings in a clean home folder with no credentials, and the ones that would call a service are reviewed only.

### Use case: How do I run a program in a container and remove it afterwards?
`docker run` starts a container from an image and runs a command in it. `--rm` deletes the container when it ends, so short runs leave nothing behind. Reviewed only, because it needs a daemon and downloads an image.

```sh
docker run --rm alpine echo hello
```

### Use case: How do I run a web server and open it from my machine?
`-d` runs the container in the background, `--name` gives it a name you can use later, and `-p 8080:80` publishes the container's port 80 on port 8080 of your machine. Reviewed only, because it needs a daemon and downloads an image.

```sh
docker run -d --name web -p 8080:80 nginx
curl http://localhost:8080
```

### Use case: How do I list my running containers?
`docker ps` shows the ID, image, status, ports and name of each running container. Reviewed only, because it needs a daemon.

```sh
docker ps
```

### Use case: How do I list all containers, including stopped ones?
`-a` adds the containers that have exited, which still use disk space until you remove them. Reviewed only, because it needs a daemon.

```sh
docker ps -a
```

### Use case: How do I read a container's logs?
`docker logs` prints what the container wrote to its output; `-f` keeps following new lines until you press Ctrl+C. Replace `web` with the name or ID that `docker ps` shows. Reviewed only, because it needs a daemon.

```sh
docker logs -f web
```

### Use case: How do I open a shell inside a running container?
`docker exec` runs a command in a container that is already running. `-i` keeps input open and `-t` gives it a terminal, so the shell behaves as it does in your own terminal. Replace `web` with the name or ID that `docker ps` shows. Reviewed only, because it needs a daemon.

```sh
docker exec -it web sh
```

### Use case: How do I stop and remove a container?
`docker stop` asks the program to quit, and `docker rm` deletes the stopped container. Replace `web` with the name or ID that `docker ps` shows. Reviewed only, because it needs a daemon.

Warning: a removed container loses every change that was not written to a volume.

```sh
docker stop web
docker rm web
```

### Use case: How do I build an image from a Dockerfile?
Run it in the folder that holds the `Dockerfile`. `-t` names the image, and the final `.` is the folder whose files the build can use. Reviewed only, because it needs a daemon.

```sh
docker build -t demo .
```

### Use case: How do I list my images?
`docker images` shows each image's name, tag, ID and size, so you can see what takes disk space. Reviewed only, because it needs a daemon.

```sh
docker images
```

### Use case: How do I share a folder with a container?
`-v` mounts a folder of your machine into the container, and `-w` sets the folder the command starts in. Reviewed only, because it needs a daemon and downloads an image.

Warning: the container can change or delete the files in a folder you mount, so mount only what it needs.

```sh
docker run --rm -v "$PWD":/work -w /work alpine ls
```

### Use case: How do I pass a setting to a container?
`-e` sets an environment variable inside the container. Reviewed only, because it needs a daemon and downloads an image.

```sh
docker run --rm -e GREETING=hello alpine printenv GREETING
```

### Use case: How do I keep a container's data after it is removed?
A volume is storage that Docker manages outside the container. Create it, then mount it with `-v name:/path`; what the program writes there stays when the container is removed. Reviewed only, because it needs a daemon and downloads an image.

```sh
docker volume create data
docker run --rm -v data:/data alpine sh -c 'echo hi > /data/file'
```

### Use case: How do I copy a file out of a container?
`docker cp` copies between a container and your machine; here the file goes into the current folder (`.`). Replace `web` with the name or ID that `docker ps` shows. Reviewed only, because it needs a daemon.

```sh
docker cp web:/etc/nginx/nginx.conf .
```

### Use case: How do I free disk space that Docker uses?
`docker system prune` removes stopped containers, unused networks, dangling images and build cache, and asks you to confirm first. Reviewed only, because it needs a daemon.

Warning: read the list before you answer `y`, because removed containers and images cannot be recovered.

```sh
docker system prune
```

### Examples
Print the version of the client, which needs no daemon; reviewed only, because the output changes with each release:

```sh
docker --version
```

Read the help for `docker run` without running it; reviewed only, because the text changes with each release:

```sh
docker run --help
```

List the contexts, which are the daemons the client can talk to; the default one is named `default`:

```sh short="List contexts, the daemons the client can talk to"
docker context ls --format '{{.Name}}'
```

### Subcommands
`docker run` starts a container from an image. `docker ps` lists containers. `docker build` makes an image from a `Dockerfile`. `docker exec` runs a command in a running container. `docker images` lists images. `docker context` chooses which daemon to use.

### Common mistakes
A container is removed only when you remove it: stopped containers and unused images pile up and use disk space, so add `--rm` to short runs and clean up with `docker system prune`, after reading what it will delete. A port or folder you publish with `-p` or `-v` opens a path from the container to your machine, so mount only what is needed. Do not put secrets in an image or a `Dockerfile`, because they stay in the layers. A container that is stopped loses its changes unless they were written to a volume. Commands that run as root inside the container are not the same as being root on your machine, but a mounted folder can be changed by it.

### Portability
The client commands above are the same everywhere; what differs is the daemon behind them (Docker Desktop, Colima, Lima or the Docker Engine on Linux). The `docker context ls` example was executed on Docker 29.9.2 (client only, with no daemon) (see the development guide for the exact check); the use cases and the other examples are reviewed only.

## Upstream
### About upstream docker
This is the upstream Docker command-line client. The version differs between systems, and it needs a daemon for most of its work.
