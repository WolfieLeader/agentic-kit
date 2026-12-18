import { isGlobalOrBareIdentifier, isStaticString, unwrapExpression, type AstNode, type RuleModule } from "../ast.ts";

function isStaticRegExpSource(node: AstNode | undefined): boolean {
  const target = unwrapExpression(node);
  if (target === undefined) return true;
  if (isStaticString(target)) return true;
  if (target.type === "Literal" && target.value instanceof RegExp) return true;
  return false;
}

export const noDynamicRegexp: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description: "Disallow constructing RegExp from non-static expressions to prevent ReDoS and regex injection.",
    },
    messages: {
      dynamic:
        "Dynamic RegExp construction can trigger ReDoS or regex injection; use a static regex literal (/.../), a static string pattern, or an exact string check instead.",
    },
    schema: [],
  },
  create(context) {
    const check = (node: AstNode): void => {
      if (!isGlobalOrBareIdentifier(node.callee, "RegExp")) return;
      const firstArg = node.arguments?.[0];
      if (firstArg === undefined) return;
      if (!isStaticRegExpSource(firstArg)) {
        context.report({ node, messageId: "dynamic" });
      }
    };

    return {
      NewExpression: check,
      CallExpression: check,
    };
  },
};
