import type { CodegenConfig } from "@graphql-codegen/cli";

// Time is an ISO 8601 string in JSON, but client-preset v6 defaults to unknown.
const scalars = { Time: "string" } as const;

const config: CodegenConfig = {
  schema: "../schema/*.graphql",
  documents: ["src/**/*.{ts,tsx}", "!src/generated/**"],
  generates: {
    "src/generated/": {
      preset: "client",
      config: {
        useTypeImports: true,
        scalars,
        // Apollo requests __typename on non-root selections even when the query omits it.
        nonOptionalTypename: true,
        skipTypeNameForRoot: true,
      },
    },
    // Fixtures need full schema object types that client-preset v6 omits.
    "src/generated/base-types.ts": {
      plugins: ["typescript"],
      config: {
        useTypeImports: true,
        scalars,
        // Fixtures must remain assignable to operation result types.
        nonOptionalTypename: true,
        avoidOptionals: true,
      },
    },
  },
  ignoreNoDocuments: true,
};

export default config;
