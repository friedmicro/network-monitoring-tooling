# network-monitoring-tools
A set of misc network monitoring tools, daemons, and services for managing small networks\lab environments with a lot of custom services. Directed more at quick observability for developer environments and automated healing of issues that are not worth fixing in dev labs over more enterprise oriented features.

To be clear this is not something you should ever deploy in an enterprise environment outside of maybe a lab. It 100% is not designed for it.

## Why
In an ideal world you should be able to fix things so you're not having automated reboots of software deployments. Sadly, this is not an ideal world rather in reality sometimes the only solution is to reboot it. For example software designed for a home or homelab is often fairly brittle and imperfect at best or you might be running something custom\out of tree that might even contain your own patches. There needs to be a mechanism to allow you to automatically restore\repair the system or otherwise it's simply not possible to run more unstable software. And in an ideal world you would also have really robust monitoring and pager duty, but for a homelab or dev environment that is insanely overkill...if you're the only one debugging issues a simple notification on our taskbar and a ping in a communication channel of choice is perfectly fine.

## To build\use
If you want to override any environment variables feel free to do so as the defaults are largely specific to my environment. All projects are build with `go build .` with the exception of waybar which is built with `cargo build --release`. Do note the waybar (https://github.com/alexays/waybar) component depends on: https://github.com/friedmicro/waybar-net-daemon.

## Components
- kuma-add-monitor: Adds an HTTP monitor for a domain to uptime kuma (unofficial API). Sets the "Discord Alert" notification by default with a retry count of 1 as this is what I prefer (you likely will want to change this).
- network-status: Takes metrics from uptime kuma (https://github.com/louislam/uptime-kuma) and converts them into a simple JSON api that reports what is online and what is offline.
- vm-restart-service: A single rest API that executes a SSH connection depending upon the hypervisor node (TrueNAS Scale or Proxmox) and reboots the requested VM
- vm-watchdog: My personal service used for monitoring services that are unstable on my network and I am comfortable just rebooting. This is specific to me, but is a good example of how to use these.
- waybar: A simple binary that output the current network status to waybar
