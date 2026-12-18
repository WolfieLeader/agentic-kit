import {
  getIdentifierName,
  getMemberPropertyName,
  isGlobalOrBareIdentifier,
  unwrapExpression,
  type AstNode,
  type RuleModule,
} from "../ast.ts";

const ENV_HOSTS = ["process", "Bun", "Deno"] as const;

function getEnvSource(node: AstNode): string | undefined {
  if (getMemberPropertyName(node) !== "env") return undefined;

  const obj = unwrapExpression(node.object);
  if (obj === undefined) return undefined;

  for (const host of ENV_HOSTS) {
    if (isGlobalOrBareIdentifier(obj, host)) {
      return `${host}.env`;
    }
  }

  if (
    obj.type === "MetaProperty" &&
    getIdentifierName(obj.meta) === "import" &&
    getIdentifierName(obj.property) === "meta"
  ) {
    return "import.meta.env";
  }

  return undefined;
}

export const envOnlyInConfig: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description: "Disallow reading environment variables outside the dedicated configuration module.",
    },
    messages: {
      envAccess:
        "Do not read '{{source}}' directly outside the configuration module; parse and export typed config in a dedicated config module and lift this rule there via an override().",
    },
    schema: [],
  },
  create(context) {
    return {
      MemberExpression(node) {
        const source = getEnvSource(node);
        if (source !== undefined) {
          context.report({
            node,
            messageId: "envAccess",
            data: { source },
          });
        }
      },
    };
  },
};
