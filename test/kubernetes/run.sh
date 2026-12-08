#!/bin/bash

REPO_HOME=$(git rev-parse --show-toplevel)

# clean up
kubectl delete namespace test --ignore-not-found=true --wait=true
kubectl create namespace test


# deploy
kubectl apply -k ${REPO_HOME}/test/kubernetes/test
kubectl set image -n test deployment/example example=ghcr.io/rakutentech/passenger-go-exporter/passenger-app:$PASSENGER_VERSION
kubectl scale -n test deploy/example --replicas=1
kubectl -n test rollout status deploy/example

POD_IP=$(kubectl get pod -n test -o=jsonpath='{.items[0].status.podIP}')

# test
# Fetch metrics via a Pod and `kubectl logs` instead of `kubectl run --rm -i`,
# which can lose output of short-lived containers. Retry while the exporter warms up.
fetched=false
for i in $(seq 1 10); do
  kubectl delete pod curl -n test --ignore-not-found=true --wait=true > /dev/null
  kubectl run curl -n test --restart=Never --image=curlimages/curl:latest -- -sf http://${POD_IP}:9768/metrics
  # wait for either terminal phase so that a failed curl is retried promptly
  for _ in $(seq 1 60); do
    phase=$(kubectl get pod curl -n test -o jsonpath='{.status.phase}')
    if [ "${phase}" = "Succeeded" ] || [ "${phase}" = "Failed" ]; then
      break
    fi
    sleep 1
  done
  kubectl logs -n test pod/curl > metrics.txt || true
  if grep -q "^passenger_go_" metrics.txt; then
    fetched=true
    break
  fi
  echo "metrics not ready (attempt ${i}), retrying..."
  sleep 5
done
kubectl delete pod curl -n test --ignore-not-found=true > /dev/null
if [ "${fetched}" != "true" ]; then
  echo "failed to fetch metrics."
  kubectl get pods -n test -o wide
  kubectl logs -n test deploy/example -c passenger-exporter || true
  exit 1
fi
metrics=(
  "passenger_go_process_count"
  "passenger_go_process_processed"
  "passenger_go_process_real_memory_bytes"
  "passenger_go_wait_list_size"
)
for metric in "${metrics[@]}"
do
  echo "check ${metric} metrics."
  grep -E "^${metric}.*" metrics.txt > /dev/null
  if [ $? -ne 0 ]; then
    echo "not found ${metric}"
    exit 1;
  fi
done
echo "all metrics exists."