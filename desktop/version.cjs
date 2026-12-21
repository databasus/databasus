const { version, installationMethod } = require("./package.json");

process.env.APP_VERSION = version;

if (installationMethod) process.env.DATABASUS_INSTALLATION_METHOD = installationMethod;

require("./src/main.cjs");
