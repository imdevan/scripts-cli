const stage = process.env.NODE_ENV || "dev"
const isProduction = stage === "production"

export default {
  url: isProduction ? "https://devan.gg/scripts-cli" : "http://localhost:4321",
  basePath: isProduction ? "/scripts-cli" : "/",
  github: "https://github.com/imdevan/scripts-cli/",
  githubDocs: "https://github.com/imdevan/scripts-cli/",
  title: "scripts",
  description: "Easily see and run your project scripts.",
}
