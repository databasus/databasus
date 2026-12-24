import type { InstallationTexts } from "./InstallationComponent";

export type InstallMethod = "Automated Script" | "Docker Run" | "Docker Compose" | "Helm";

type CodeBlock = {
  label: string;
  code: string;
};

type Installation = {
  icon: string;
  label: string;
  code: string | CodeBlock[];
  language: string;
  description: string;
};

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
      language: "bash",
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
      language: "bash",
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
      label: "Docker Compose",
      language: "yaml",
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
      language: "bash",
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
  };
}

export const methods: InstallMethod[] = [
  "Automated Script",
  "Docker Run",
  "Docker Compose",
  "Helm",
];
