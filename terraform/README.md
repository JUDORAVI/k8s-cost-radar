# Terraform for K8s Cost Radar

Two self-contained root modules:

- `terraform/ecs` — ECR + CloudWatch + ECS Fargate + ALB, with Container Insights.
- `terraform/eks` — EKS control plane + managed node group on the default VPC.

## ECS

```bash
cd terraform/ecs
terraform init
terraform plan -var="image=ghcr.io/JUDORAVI/k8s-cost-radar:latest"
terraform apply
```

## EKS

```bash
cd terraform/eks
terraform init
terraform apply
aws eks update-kubeconfig --region us-east-1 --name k8s-cost-radar-dev
kubectl apply -k k8s/
```

> These modules use the default VPC when `vpc_id`/`subnet_ids` are empty.
> No remote backend is configured; add one before team use.
