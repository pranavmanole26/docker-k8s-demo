# docker-k8s-demo
made for study of golang code deployment using docker, k8s, AWS, travis etc.

## Using ConfigMap

### 1. Writing configurations in the definition file
In this we can create a configmap definition file as `demo-config.yaml` and run `kubectl create -f demo-config.yaml` command.
### 2. Writing configurations in a separate file
In this approach we can create on a configuration file as `config.yaml` and run `kubcetl create configmap demo-config-1.yaml --from-file=config.yaml` 
