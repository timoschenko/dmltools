import * as esbuild from "esbuild";

const production = process.argv.includes("--production");
const buildTest = process.argv.includes("--test");

if (buildTest) {
  await esbuild.build({
    entryPoints: ["src/server.test.ts"],
    bundle: true,
    outfile: "dist-test/server.test.js",
    external: ["node:*"],
    format: "cjs",
    platform: "node",
    target: "node20",
    sourcemap: false,
  });
} else {
  await esbuild.build({
    entryPoints: ["src/extension.ts"],
    bundle: true,
    outfile: "dist/extension.js",
    external: ["vscode"],
    format: "cjs",
    platform: "node",
    target: "node20",
    sourcemap: !production,
    minify: production,
  });
}
