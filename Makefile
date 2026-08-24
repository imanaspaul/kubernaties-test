.PHONY: clear build dev-deploy dev-status dev-down

clear:
	@docker kill $$(docker ps -q) 2>/dev/null || true
	@docker rm -f $$(docker ps -aq) 2>/dev/null || true

build:
	@docker build -t k8s-demo-app:latest .

dev-deploy: clear build
	@echo "Deploying all manifests inside k8s/ folder..."
	@kubectl apply -f k8s/

dev-status:
	@kubectl get pods,svc

dev-down:
	@echo "Removing resources from the cluster..."
	@kubectl delete -f k8s/
