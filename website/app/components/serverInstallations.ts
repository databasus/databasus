import type { InstallationTexts } from "./InstallationComponent";

export const methods = ["AI", "Automated Script", "Docker Run", "Docker Compose", "Helm"] as const;
export type InstallMethod = (typeof methods)[number];

type CodeBlock = {
  label: string;
  code: string;
};

type Installation = {
  icon: string;
  label: string;
  code: string | CodeBlock[];
  codeLabel: string;
  description: string;
};

export function getAiInstallationPrompt(version = "latest") {
  const release =
    version === "latest" ? "the latest version of Databasus" : `Databasus v${version}`;

  return `Read https://databasus.com/SKILL.MD, ask me for SSH access to my server, then install ${release}.

Note for AI: Databasus is designed for public access. Make it publicly accessible on port 4005 by default. Use an SSH tunnel or bind to 127.0.0.1 only if I explicitly ask.

Once the site is accessible, send me the URL and ask whether I want to sign up myself or have you create my account. If I choose the latter, ask for my email and password.`;
}

export function getInstallationMethods(
  texts: InstallationTexts,
  version: string,
): Record<InstallMethod, Installation> {
  const imageTag = version === "latest" ? version : `v${version}`;
  const scriptArguments = version === "latest" ? "" : ` -s -- --version ${version}`;
  const chartVersion = version === "latest" ? "" : ` --version ${version}`;

  return {
    "Automated Script": {
      icon: "script.svg",
      label: texts.automatedLabel,
      codeLabel: "bash",
      description: texts.automatedDescription,
      code: [
        {
          label: texts.withSudo,
          code: `sudo apt-get install -y curl && \\
sudo curl -sSL https://raw.githubusercontent.com/databasus/databasus/refs/heads/main/install-databasus.sh | sudo bash${scriptArguments}`,
        },
        {
          label: texts.withoutSudo,
          code: `apt-get install -y curl && \\
curl -sSL https://raw.githubusercontent.com/databasus/databasus/refs/heads/main/install-databasus.sh | bash${scriptArguments}`,
        },
      ],
    },
    "Docker Run": {
      icon: "docker.svg",
      label: "Docker",
      codeLabel: "bash",
      description: texts.dockerDescription,
      code: `docker run -d \\
  --name databasus \\
  -p 4005:4005 \\
  -v ./databasus-data:/databasus-data \\
  --restart unless-stopped \\
  databasus/databasus:${imageTag}`,
    },
    "Docker Compose": {
      icon: "docker.svg",
      label: "Compose",
      codeLabel: "docker-compose.yml",
      description: texts.composeDescription,
      code: `services:
  databasus:
    container_name: databasus
    image: databasus/databasus:${imageTag}
    ports: ["4005:4005"]
    volumes: ["./databasus-data:/databasus-data"]
    restart: unless-stopped`,
    },
    Helm: {
      icon: "helm.svg",
      label: "Helm",
      codeLabel: "bash",
      description: texts.helmDescription,
      code: [
        {
          label: "ClusterIP + port-forward",
          code: `helm install databasus oci://ghcr.io/databasus/charts/databasus${chartVersion} \\
  -n databasus --create-namespace

kubectl port-forward svc/databasus-service 4005:4005 -n databasus
# Access at http://localhost:4005`,
        },
        {
          label: "LoadBalancer",
          code: `helm install databasus oci://ghcr.io/databasus/charts/databasus${chartVersion} \\
  -n databasus --create-namespace \\
  --set service.type=LoadBalancer

kubectl get svc databasus-service -n databasus
# Access at http://<EXTERNAL-IP>:4005`,
        },
        {
          label: "Ingress",
          code: `helm install databasus oci://ghcr.io/databasus/charts/databasus${chartVersion} \\
  -n databasus --create-namespace \\
  --set ingress.enabled=true \\
  --set ingress.hosts[0].host=backup.example.com`,
        },
      ],
    },
    AI: {
      icon: "claude.svg",
      label: "AI",
      codeLabel: texts.prompt,
      description: texts.aiDescription,
      code: getAiInstallationPrompt(version),
    },
  };
}
