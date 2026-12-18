const { app } = require("electron");

app.whenReady().then(() => {
  console.log("Databasus ready");
  app.quit();
});
