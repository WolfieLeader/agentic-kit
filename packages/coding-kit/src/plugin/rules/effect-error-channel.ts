import {
  getBlockStatements,
  getIdentifierName,
  getMemberPropertyName,
  getObjectProperty,
  hasSpreadElement,
  isAstNode,
  isUndefinedNode,
  unwrapExpression,
  type AstNode,
  type RuleModule,
} from "../ast.ts";

const TRY_METHODS = new Set(["try", "tryPromise"]);
const CATCH_METHODS = new Set(["catch", "catchAll", "catchAllCause", "catchCause", "catchTag", "catchSome"]);

function isStringOrTemplateNode(node: AstNode | null | undefined): boolean {
  const target = unwrapExpression(node);
  if (target === undefined) return false;
  if (target.type === "Literal" && typeof target.value === "string") return true;
  if (target.type === "TemplateLiteral") return true;
  return false;
}

function isEffectVoidOrUndefined(node: AstNode | null | undefined): boolean {
  const target = unwrapExpression(node);
  if (target === undefined) return false;

  if (
    target.type === "MemberExpression" &&
    getIdentifierName(unwrapExpression(target.object)) === "Effect" &&
    getMemberPropertyName(target) === "void"
  ) {
    return true;
  }

  if (target.type === "CallExpression") {
    const callee = unwrapExpression(target.callee);
    if (
      callee?.type === "MemberExpression" &&
      getIdentifierName(unwrapExpression(callee.object)) === "Effect" &&
      getMemberPropertyName(callee) === "succeed"
    ) {
      const arg = target.arguments?.[0];
      return arg === undefined || isUndefinedNode(arg);
    }
  }

  return false;
}

function isSilentSwallowHandler(node: AstNode | undefined): boolean {
  const fn = unwrapExpression(node);
  if (fn === undefined) return false;
  if (fn.type !== "ArrowFunctionExpression" && fn.type !== "FunctionExpression") return false;

  const body = fn.body;
  if (!isAstNode(body)) return false;

  if (body.type !== "BlockStatement") {
    return isEffectVoidOrUndefined(body);
  }

  const statements = getBlockStatements(body);
  if (statements.length === 0) return true;
  if (statements.length === 1) {
    const only = statements[0];
    if (only?.type === "ReturnStatement") {
      return isEffectVoidOrUndefined(only.argument);
    }
  }

  return false;
}

export const effectErrorChannel: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description:
        "Require typed catch mappers in Effect.try/tryPromise, disallow silently swallowing errors with Effect.void, and disallow raw strings in Effect.die().",
    },
    messages: {
      missingCatchMapper:
        "Effect.{{method}}() without a 'catch' mapper yields an untyped UnknownException; pass { try: () => ..., catch: (cause) => new TaggedError({ cause }) }.",
      swallowedError:
        "Effect.{{method}}() silently discards errors with Effect.void; log the error, map it to a typed error, or return an explicit recovery value.",
      dieString:
        "Effect.die() with a raw string loses the stack trace; pass `new Error(...)` or a typed error instance instead.",
    },
    schema: [],
  },
  create(context) {
    return {
      CallExpression(node) {
        const callee = unwrapExpression(node.callee);
        if (callee?.type !== "MemberExpression") return;
        if (getIdentifierName(unwrapExpression(callee.object)) !== "Effect") return;

        const method = getMemberPropertyName(callee);
        if (method === undefined) return;
        const args = node.arguments ?? [];

        if (TRY_METHODS.has(method)) {
          const first = unwrapExpression(args[0]);
          if (first === undefined) return;

          if (first.type === "ArrowFunctionExpression" || first.type === "FunctionExpression") {
            context.report({ node, messageId: "missingCatchMapper", data: { method } });
            return;
          }

          if (first.type === "ObjectExpression") {
            if (!hasSpreadElement(first) && getObjectProperty(first, "catch") === undefined) {
              context.report({ node, messageId: "missingCatchMapper", data: { method } });
            }
          }
          return;
        }

        if (method === "die" && args.length > 0 && isStringOrTemplateNode(args[0])) {
          context.report({ node, messageId: "dieString" });
          return;
        }

        if (CATCH_METHODS.has(method) && args.length > 0) {
          const handler = args[args.length - 1];
          if (isSilentSwallowHandler(handler)) {
            context.report({ node, messageId: "swallowedError", data: { method } });
          }
        }
      },
    };
  },
};
