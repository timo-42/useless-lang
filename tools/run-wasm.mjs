// The first command ABI exports main() -> i32 with no imports.
import { readFile } from "node:fs/promises";

try {
    if (process.argv.length !== 3) throw new Error("usage: node tools/run-wasm.mjs FILE");
    const { instance } = await WebAssembly.instantiate(await readFile(process.argv[2]));
    const status = instance.exports.main();
    if (status !== 0 && status !== 1) throw new Error("expected exit status 0 or 1");
    process.exitCode = status;
} catch (error) {
    console.error(error.message);
    process.exitCode = 2;
}
