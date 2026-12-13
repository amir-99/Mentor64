import eslint from "@eslint/js";
import ts from "typescript-eslint";
export default [
  eslint.configs.recommended,
  ...ts.configs.recommended,
  { ignores: ["src/schema.d.ts"] },
];
