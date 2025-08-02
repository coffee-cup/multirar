import { createCli } from "./cli";

async function main() {
  const program = await createCli();
  program.parse();
}

main().catch((error) => {
  console.error("Fatal error:", error);
  process.exit(1);
});
