const stage = process.env.NODE_ENV || "dev"
const isProduction = stage === "production"

export default {
  url: isProduction ? "https://devan.gg/scripts-cli" : "http://localhost:4321",
  basePath: isProduction ? "/scripts-cli" : "/",
  github: "https://github.com/imdevan/scripts-cli/",
  githubDocs: "https://github.com/imdevan/scripts-cli/",
  title: "scripts",
  description: "Pick and run the scripts of the current package: package.json scripts and justfile recipes, with fuzzy search and a preview of what each one runs, including the scripts each one calls (bun, npm, yarn, pnpm, turbo).",
}
