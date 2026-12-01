# cpu-load-server

A small web server that does a fixed amount of CPU work for every request, built for Kubernetes autoscaling demos, with the Horizontal Pod Autoscaler or the Vertical Pod Autoscaler.

It's a multi-architecture alternative to the `php-apache` example in the Kubernetes documentation's HorizontalPodAutoscaler walkthrough. That example's image, `registry.k8s.io/hpa-example`, is built for amd64 only, so it won't run on Arm-based nodes. This one is a single static Go binary in a `scratch` image, built for amd64, arm64, arm/v7, ppc64le and s390x, and it runs as a non-root user.

## How it works

Every request to `/` runs a CPU-heavy loop, then replies with the name of the pod that served it:

```
OK! Served by cpu-load-server-7d9c8b6f5-x2k4p
```

Because the work is done per request, the CPU each pod uses depends on how much traffic it receives. Add replicas and the load is shared out between them; stop the traffic and the CPU drops back to nothing. That's exactly what the Horizontal Pod Autoscaler needs to show it scaling up, and back down again.

`/healthz` replies `ok` without doing any work, for use with probes.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | The port to listen on |
| `WORK` | `7500000` | Loop iterations per request. The default takes roughly 40 ms of CPU time on a modern core. Raise it to generate more load per request, or lower it on slower machines. |

## Deploying to Kubernetes

`cpu-load-server.yaml` creates a Deployment and a Service, both called `cpu-load-server`. The container requests 200m of CPU, with a limit of 500m, and the Service listens on port 80.

```bash
kubectl apply -f https://raw.githubusercontent.com/spurin/cpu-load-server/main/cpu-load-server.yaml
```

To generate load, run a client that calls the Service in a loop:

```bash
kubectl run -i --tty load-generator --rm --image=busybox:stable --restart=Never -- /bin/sh -c "while sleep 0.01; do wget -q -O- http://cpu-load-server; done"
```

## Using it with the Vertical Pod Autoscaler

The Vertical Pod Autoscaler (VPA) changes the CPU and memory requests of a workload's pods, rather than how many replicas it runs. As cpu-load-server's CPU use follows its traffic, it's a good way to see the VPA's CPU recommendations. Its memory use is only a few MiB, so its memory recommendation stays at the VPA's minimum, 250Mi.

The VPA isn't part of Kubernetes itself. It's an add-on from the [Kubernetes autoscaler project](https://github.com/kubernetes/autoscaler/tree/master/vertical-pod-autoscaler), with its own installation steps, and it needs the metrics server. Its images are multi-architecture too.

With the VPA installed and cpu-load-server deployed, `cpu-load-server-vpa.yaml` creates a VerticalPodAutoscaler for it in recommendation-only mode, `updateMode: "Off"`, so nothing is changed:

```bash
kubectl apply -f https://raw.githubusercontent.com/spurin/cpu-load-server/main/cpu-load-server-vpa.yaml
```

Start the load generator from above. Within a minute or two, `kubectl get vpa cpu-load-server` shows a CPU recommendation, and `kubectl describe vpa cpu-load-server` shows it in full, with its lower and upper bounds. The upper bound starts out very wide, and narrows as the VPA builds up history. While the pod is held at its 500m CPU limit, the recommendation is a little above that limit, as the VPA adds a safety margin to the usage it sees.

To have the VPA apply its recommendation, switch it to `InPlaceOrRecreate`, which resizes running pods in place where it can, and recreates them where it can't. By default, the VPA's updater leaves workloads with fewer than two replicas alone, so as this Deployment has one, set `minReplicas: 1` too:

```bash
kubectl patch vpa cpu-load-server --type=merge -p '{"spec":{"updatePolicy":{"updateMode":"InPlaceOrRecreate","minReplicas":1}}}'
```

Within a minute or so, the pod's requests change to the recommendation, and its CPU limit rises in proportion, keeping the original ratio between request and limit. The pod isn't restarted, and `kubectl describe pod` shows an `InPlaceResizedByVPA` event. With a higher limit, the pod can use more CPU, so the recommendation climbs again. New pods, for example after a `kubectl rollout restart`, are given the latest recommendation by the VPA's admission controller when they're created. The Deployment's own template isn't changed.

When the load stops, the recommendation doesn't drop straight away. The VPA bases it on a history of usage in which older samples lose half their weight every 24 hours by default, so it comes down gradually.

Don't use a VPA and a CPU-based HorizontalPodAutoscaler on this Deployment at the same time. The HPA's utilisation is a percentage of the CPU request, and that's what the VPA changes, so they'd work against each other.

Tested with VPA 1.7.3 on Kubernetes v1.35 (arm64). Each VPA release supports a particular range of Kubernetes versions, so check the compatibility table in the VPA's installation documentation and choose the release that matches your cluster. In-place resizing needs Kubernetes v1.33 or later.

## Building

See `build.sh`, which uses Docker Buildx to build and push the multi-architecture image.
