import { globSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { Kind, parse, print, visit } from "graphql";
import { expect, it } from "vitest";

it("every paginated document makes totalCount optional", () => {
  const sourceRoot = join(process.cwd(), "src");
  const files = globSync("**/*.{ts,tsx}", {
    cwd: sourceRoot,
    exclude: [
      "**/*.test.ts",
      "**/*.test.tsx",
      "generated/**",
      "app/queries.ts",
      "app/onboarding/start/queries.ts",
    ],
  }).sort();
  const checkedQueries = new Set<string>();

  for (const file of files) {
    const source = readFileSync(join(sourceRoot, file), "utf8");
    for (const match of source.matchAll(/\bgraphql\(\s*`([^`]+)`\s*\)/g)) {
      const document = parse(match[1] ?? "");
      for (const definition of document.definitions) {
        if (definition.kind !== Kind.OPERATION_DEFINITION || definition.operation !== "query") {
          continue;
        }
        visit(definition, {
          Field(field) {
            if (
              !field.arguments?.some(
                (arg) => arg.name.value === "first" || arg.name.value === "after",
              )
            ) {
              return;
            }
            for (const selection of field.selectionSet?.selections ?? []) {
              if (selection.kind !== Kind.FIELD || selection.name.value !== "totalCount") {
                continue;
              }
              const name = definition.name?.value ?? file;
              checkedQueries.add(name);
              const variable = definition.variableDefinitions?.find(
                (variable) => variable.variable.name.value === "withTotalCount",
              );
              expect(variable && print(variable), name).toBe("$withTotalCount: Boolean! = true");
              expect(selection.directives?.map(print), name).toContain(
                "@include(if: $withTotalCount)",
              );
            }
          },
        });
      }
    }
  }

  expect([...checkedQueries]).toEqual(
    expect.arrayContaining([
      "MyCardgroupsConnection",
      "CardsByCardgroupConnection",
      "MasterCatalog",
      "CatalogMasterCardsConnection",
      "AdminUsers",
      "AdminMasters",
      "AdminMasterCardsConnection",
    ]),
  );
});
