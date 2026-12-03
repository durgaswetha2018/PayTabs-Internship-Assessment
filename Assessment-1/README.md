# PayTabs – IT Administration, DevOps & Infrastructure

## Project Overview
This project demonstrates Linux administration, Nginx hosting, Prometheus monitoring, troubleshooting, Bash automation, and Docker deployment for the PayTabs Infrastructure Internship Assessment.

## Technologies Used
- Linux (Ubuntu)
- Nginx
- Docker
- Prometheus
- Node Exporter
- Bash
- Git and GitHub

## Implementations

1. Linux user administration and security configuration.
2. Nginx web hosting with access and error logs.
3. Prometheus and Node Exporter monitoring.
4. Network and server troubleshooting.
5. Bash health-check script at `/usr/local/bin/healthcheck.sh`.
6. Docker image `paytabs-nginx:v1` and container `paytabs-web`.

## Docker Commands

Build:
`docker build -t paytabs-nginx:v1 ./docker`

Run:
`docker run -d --name paytabs-web -p 8081:80 --restart unless-stopped paytabs-nginx:v1`

Test:
`curl -I http://localhost:8081`

## Documentation
- Detailed guide: `docs/INFRASTRUCTURE.md`
- Architecture: `docs/architecture.mmd`

## Environment Limitations
Implemented in GitHub Codespaces. SSH hardening and firewall rules were prepared but not fully activated or verified as production controls. Prometheus and Node Exporter targets were verified. Grafana was not configured; rsyslog service operation was not verified.

## Author
Durga M.
MSc Applied Data Science
SRM Institute of Science and Technology
