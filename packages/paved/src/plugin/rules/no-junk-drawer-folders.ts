import { getStringValue, type AstNode, type RuleModule } from "../ast.ts";

const JUNK_DRAWER_SEGMENTS = new Set(["utils", "helpers", "common", "misc"]);
const EXTENSION_SUFFIX = /\.(?:[cm]?[jt]sx?)$/i;

function isLocalOrAliasSpecifier(specifier: string): boolean {
  return (
    specifier.startsWith(".") ||
    specifier.startsWith("/") ||
    specifier.startsWith("@/") ||
    specifier.startsWith("~/") ||
    specifier.startsWith("#") ||
    specifier.startsWith("src/")
  );
}

function findJunkDrawerSegment(specifier: string): string | undefined {
  if (!isLocalOrAliasSpecifier(specifier)) return undefined;

  const withoutQuery = specifier.split("?")[0] ?? specifier;
  const cleaned = withoutQuery.startsWith("#")
    ? (withoutQuery.slice(1).split("#")[0] ?? "")
    : (withoutQuery.split("#")[0] ?? "");
  const withoutExt = cleaned.replace(EXTENSION_SUFFIX, "");

  const segments = withoutExt.split("/").filter((s) => s.length > 0 && s !== "." && s !== "..");
  for (const segment of segments) {
    const lower = segment.toLowerCase();
    if (JUNK_DRAWER_SEGMENTS.has(lower)) {
      return segment;
    }
  }

  return undefined;
}

export const noJunkDrawerFolders: RuleModule = {
  meta: {
    type: "suggestion",
    docs: {
      description:
        "Disallow imports from vague catch-all folders (utils, helpers, common, misc) in favor of domain-named modules.",
    },
    messages: {
      junkDrawer:
        "Avoid importing from catch-all path '{{source}}' ('{{segment}}'); move this code into a domain-named module (e.g., billing/, auth/, dates/).",
    },
    schema: [],
  },
  create(context) {
    const checkSource = (sourceNode: AstNode | null | undefined): void => {
      const source = getStringValue(sourceNode);
      if (source === undefined || sourceNode === null || sourceNode === undefined) return;
      const segment = findJunkDrawerSegment(source);
      if (segment !== undefined) {
        context.report({
          node: sourceNode,
          messageId: "junkDrawer",
          data: { source, segment },
        });
      }
    };

    return {
      ImportDeclaration(node) {
        checkSource(node.source);
      },
      ExportNamedDeclaration(node) {
        checkSource(node.source);
      },
      ExportAllDeclaration(node) {
        checkSource(node.source);
      },
      ImportExpression(node) {
        checkSource(node.source);
      },
    };
  },
};
