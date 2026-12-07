package examplecheck

import "strings"

// The docker use cases all need a daemon, which the tests do not start, and
// most download an image, so they are reviewed only.
func init() {
	for _, code := range []string{
		"docker run -d --name web -p 8080:80 nginx\ncurl http://localhost:8080",
		"docker ps -a",
		"docker logs -f web",
		"docker exec -it web sh",
		"docker stop web\ndocker rm web",
		"docker images",
		"docker run --rm -v \"$PWD\":/work -w /work alpine ls",
		"docker run --rm -e GREETING=hello alpine printenv GREETING",
		"docker volume create data\ndocker run --rm -v data:/data alpine sh -c 'echo hi > /data/file'",
		"docker cp web:/etc/nginx/nginx.conf .",
		"docker system prune",
	} {
		expected[strings.TrimSpace(code)] = expectation{notRun: true}
	}
}
