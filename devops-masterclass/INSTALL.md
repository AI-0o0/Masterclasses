# Installation and browser-Linux guide

Use Path A to work in Linux from a browser. Use Path B on Windows WSL2, Path C on macOS, or Path D on Ubuntu/Linux. The Markdown course remains the source of truth.

## Path A - GitHub Codespaces

GitHub Codespaces is a hosted Linux development environment. GitHub Free personal accounts currently have included Codespaces usage, but limits, eligibility, storage, and billing rules can change. Check the official [included usage](https://docs.github.com/en/billing/reference/product-usage-included) and [billing](https://docs.github.com/en/billing/concepts/product-billing/github-codespaces) pages first. Stop or delete the codespace when finished.

1. Put this repository in GitHub without secrets, `.env` files, Terraform state, or AWS credentials.
2. Open **Code -> Codespaces -> Create codespace on main**.
3. Choose the smallest machine and do not enable prebuilds.
4. In the terminal run:

```bash
uname -a
git --version
python3 --version
docker --version
docker compose version
```

If Docker is unavailable, complete Python, Git, Markdown, CI, and planning tasks in the browser terminal. GitHub Actions can run the container build. Do not use an unreviewed install script.

Run the API:

```bash
docker compose -f app/compose.yaml config
docker compose -f app/compose.yaml up --build
```

In a second terminal:

```bash
curl --fail http://127.0.0.1:8000/health
curl -X POST http://127.0.0.1:8000/notes -H 'content-type: application/json' -d '{"text":"browser Linux"}'
curl --fail http://127.0.0.1:8000/notes
```

Expected: HTTP 200 health and a notes response containing `browser Linux`. In the Codespaces Ports panel, set port 8000 to **Private**. Never forward PostgreSQL.

Stop the stack with `docker compose -f app/compose.yaml down`, then stop or delete the codespace.

## Path B - Windows with WSL2

WSL2 is Windows Subsystem for Linux version 2, a Linux environment hosted by Windows. From an elevated PowerShell window run:

```powershell
wsl --install -d Ubuntu
```

Restart if Windows asks, open Ubuntu, create a Linux user/password, and run `cat /etc/os-release`. Keep the repository inside Linux, such as `~/projects/devops`, for better file performance. Follow the Ubuntu Docker steps below inside Ubuntu. Docker Desktop with WSL integration is an alternative; do not install Docker twice.

Verify from Ubuntu:

```bash
uname -a
docker version
docker compose version
```

If Docker is managed by Docker Desktop, start Docker Desktop and enable Ubuntu WSL integration.

## Path C - macOS

Install Docker Desktop from the official [Docker macOS guide](https://docs.docker.com/desktop/setup/install/mac-install/), open it, and run:

```bash
uname -a
docker version
docker compose version
git --version
python3 --version
```

On Apple Silicon, confirm image architecture or use multi-platform images. These commands were not run on macOS in this workspace.

## Path D - Ubuntu or other Linux

Review Docker's current [official Ubuntu guide](https://docs.docker.com/engine/install/ubuntu/) before running these commands. They require `sudo`.

```bash
cat /etc/os-release
uname -m
sudo apt-get update
sudo apt-get install -y ca-certificates curl
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo \"$VERSION_CODENAME\") stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo systemctl enable --now docker
sudo docker run --rm hello-world
```

Optional non-root Docker access:

```bash
sudo usermod -aG docker "$USER"
```

The Docker group grants effectively root-level access. Use it only on a machine you control, then sign out and in.

Install Python tools:

```bash
sudo apt-get install -y python3 python3-venv python3-pip git curl jq
python3 -m venv .venv
. .venv/bin/activate
python -m pip install --upgrade pip
python -m pip install -r app/requirements.txt pytest==8.3.4 httpx==0.28.1
```

Install the exact Terraform version in `infra/versions.tf` using the official [Terraform install guide](https://developer.hashicorp.com/terraform/install), then run:

```bash
terraform version
terraform -chdir=infra fmt -check
terraform -chdir=infra init -backend=false
terraform -chdir=infra validate
```

## AWS warning

ECS/Fargate, load balancers, public IPv4 addresses, NAT gateways, databases, ECR storage, and CloudWatch logs can cost money. AWS Free Tier eligibility depends on account, plan, region, service, and current terms. Check [AWS Free Tier](https://aws.amazon.com/free/), [Fargate pricing](https://aws.amazon.com/fargate/pricing/), and [ECS pricing](https://aws.amazon.com/ecs/pricing/). Set a budget alert, review the full plan, record resource names, and destroy temporary resources:

```bash
terraform -chdir=infra destroy
```

## Verification checklist

- [ ] Linux is available in Codespaces or Ubuntu.
- [ ] Docker and Compose report versions.
- [ ] Compose config exits 0.
- [ ] `/health` returns HTTP 200.
- [ ] `python -m compileall -q app` exits 0.
- [ ] Terraform format and validation pass after installation.
- [ ] No secret, state file, or personal token is committed.
