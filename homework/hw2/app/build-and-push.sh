docker build -f Dockerfile -t api:v3 --build-arg APP_VERSION=v3 .

minikube image load api:v3