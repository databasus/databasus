// The data folder inside the container, where the Docker image and the Helm chart mount the data volume.
// eslint-disable-next-line i18next/no-literal-string -- a file path
const DATA_FOLDER = '/databasus-data/backups';

export const getLocalStorageFolder = (subPath: string | undefined): string =>
  subPath ? `${DATA_FOLDER}/${subPath}` : DATA_FOLDER;
