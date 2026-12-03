# PayTabs DevOps Infrastructure Project

## 1. Project Overview

This project demonstrates Linux administration, web hosting,
monitoring, troubleshooting, and infrastructure automation.

Environment: Ubuntu 24.04.5 LTS (GitHub Codespaces)

Note: This project runs inside a Codespaces container,
not a dedicated production Linux virtual machine.

## 2. Linux Setup and Security

- Created adminuser and appuser.
- Added adminuser to the sudo group.
- Generated an ED25519 SSH key pair.
- Configured password aging policies.
- Prepared SSH hardening configuration.
- Prepared UFW rules for ports 22, 80 and 443.

Environment limitations:
- UFW was not enabled because Codespaces manages networking.
- SSH hardening was staged but not applied by restarting sshd.

## 3. Nginx Web Hosting

- Installed Nginx.
- Created website directory: /var/www/paytabs
- Created custom Nginx site configuration.
- Configured access and error logs.
- Tested the website using curl.
- Verified Nginx configuration using nginx -t.

Website hostname: paytabs.local

## 4. Monitoring

Installed:
- Prometheus Node Exporter
- Prometheus

Node Exporter metrics endpoint:
http://localhost:9100/metrics

Prometheus endpoint:
http://localhost:9090

Prometheus target verification:
- node: UP
- prometheus: UP

Grafana is optional and deferred.

## 5. Troubleshooting

Tools practised:
- ping
- curl
- ss
- ps
- nginx -t
- tail

Troubleshooting example:
A request to /does-not-exist returned HTTP 404.

The Nginx access log recorded the request and status code.
The error log remained empty, which is normal for this 404.

## 6. Health Check Automation

Script location:
/usr/local/bin/healthcheck.sh

The script reports:
- Hostname
- System uptime
- CPU load
- Memory usage
- Disk usage
- Top five processes
- Nginx process status

Execution:
/usr/local/bin/healthcheck.sh

## 7. Architecture

User
 |
 v
Nginx Web Server (Port 80)
 |
 v
PayTabs Website (/var/www/paytabs)

Prometheus (Port 9090)
 |
 v
Node Exporter (Port 9100)
 |
 v
System Metrics

## 8. Environment Limitations

GitHub Codespaces is a containerized development environment.
Some production server features, including systemd service
management and host firewall control, are not fully available.

The project distinguishes between configurations prepared
and services actually verified as running.

## 9. Conclusion

This project demonstrates practical Linux administration,
Nginx hosting, Prometheus monitoring, troubleshooting,
and Bash automation in a development environment.

## 10. Docker Deployment

Created a custom Docker image using nginx:alpine.

Image name: paytabs-nginx:v1

Container name: paytabs-web

Port mapping: Host 8081 -> Container 80

Restart policy: unless-stopped

Build command:
docker build -t paytabs-nginx:v1 ./docker

Run command:
docker run -d --name paytabs-web -p 8081:80 --restart unless-stopped paytabs-nginx:v1

Verification:
docker ps
docker logs paytabs-web
docker port paytabs-web

Website test:
curl http://localhost:8081

The Docker container serves the PayTabs website independently
of the host Nginx installation.
