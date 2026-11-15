docker build -f Dockerfile -t api:v1 --build-arg APP_VERSION=v1 .
docker build -f Dockerfile -t api:v2 --build-arg APP_VERSION=v2 .

minikube image load api:v1
minikube image load api:v2