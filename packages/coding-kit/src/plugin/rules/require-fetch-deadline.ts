import {
  getIdentifierName,
  getObjectProperty,
  hasSpreadElement,
  isGlobalOrBareIdentifier,
  isUndefinedNode,
  unwrapExpression,
  type AstNode,
  type RuleModule,
} from "../ast.ts";

function optionsHaveSignalOrSpread(node: AstNode | undefined): "present" | "missing" | "unknown" {
  const target = unwrapExpression(node);
  if (target === undefined || isUndefinedNode(target)) return "missing";
  if (target.type === "Literal" && target.value === null) return "missing";
  if (target.type !== "ObjectExpression") return "unknown";
  if (hasSpreadElement(target)) return "present";
  return getObjectProperty(target, "signal") !== undefined ? "present" : "missing";
}

function isRequestWithSignal(node: AstNode | undefined): boolean {
  const target = unwrapExpression(node);
  if (target?.type !== "NewExpression") return false;
  if (getIdentifierName(unwrapExpression(target.callee)) !== "Request") return false;
  const initArg = target.arguments?.[1];
  return optionsHaveSignalOrSpread(initArg) !== "missing";
}

export const requireFetchDeadline: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description: "Require an AbortSignal deadline on outbound fetch() calls to prevent unbounded hangs.",
    },
    messages: {
      missingSignal:
        "Outbound fetch() call has no abort signal and can hang indefinitely; pass { signal: AbortSignal.timeout(ms) } or forward a caller AbortSignal.",
    },
    schema: [],
  },
  create(context) {
    return {
      CallExpression(node) {
        if (!isGlobalOrBareIdentifier(node.callee, "fetch")) return;
        const args = node.arguments ?? [];
        if (args.length === 0) return;

        if (args.length === 1) {
          if (isRequestWithSignal(args[0])) return;
          context.report({ node, messageId: "missingSignal" });
          return;
        }

        const status = optionsHaveSignalOrSpread(args[1]);
        if (status === "missing") {
          context.report({ node, messageId: "missingSignal" });
        }
      },
    };
  },
};
