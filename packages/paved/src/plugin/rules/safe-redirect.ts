import {
  getIdentifierName,
  getMemberPropertyName,
  getStringValue,
  unwrapExpression,
  type AstNode,
  type RuleModule,
} from "../ast.ts";

const REDIRECT_RECEIVERS = new Set(["Response", "NextResponse", "c", "ctx", "context", "res", "response", "reply"]);

const LOCATION_METHODS = new Set(["assign", "replace"]);

const SAFE_HELPER_PATTERN = /^(?:safe|validate|sanitize|toSafe|assertSafe)Redirect/i;

function isSafeStaticRelativePath(text: string): boolean {
  return text.startsWith("/") && !text.startsWith("//") && !text.startsWith("/\\");
}

function isSafeRedirectTarget(node: AstNode | undefined): boolean {
  const target = unwrapExpression(node);
  if (target === undefined) return true;

  const staticText = getStringValue(target);
  if (staticText !== undefined) {
    return isSafeStaticRelativePath(staticText);
  }

  // Allow `new URL("/static-path", request.url)` (standard in Fetch / Workers).
  if (target.type === "NewExpression" && getIdentifierName(unwrapExpression(target.callee)) === "URL") {
    const firstArg = getStringValue(target.arguments?.[0]);
    if (firstArg !== undefined && isSafeStaticRelativePath(firstArg)) {
      return true;
    }
    return false;
  }

  // Allow explicit redirect sanitization helpers such as `safeRedirectUrl(target)`.
  if (target.type === "CallExpression") {
    const callee = unwrapExpression(target.callee);
    const calleeName = callee?.type === "MemberExpression" ? getMemberPropertyName(callee) : getIdentifierName(callee);
    if (calleeName !== undefined && SAFE_HELPER_PATTERN.test(calleeName)) {
      return true;
    }
  }

  return false;
}

function isLocationObject(node: AstNode | null | undefined): boolean {
  const target = unwrapExpression(node);
  if (target === undefined) return false;
  if (getIdentifierName(target) === "location") return true;
  if (target.type === "MemberExpression" && getMemberPropertyName(target) === "location") {
    const owner = getIdentifierName(unwrapExpression(target.object));
    return owner === "window" || owner === "self" || owner === "globalThis" || owner === "document";
  }
  return false;
}

function isLocationHrefTarget(node: AstNode | null | undefined): boolean {
  const target = unwrapExpression(node);
  if (target === undefined) return false;
  if (isLocationObject(target)) return true;
  if (target.type === "MemberExpression" && getMemberPropertyName(target) === "href") {
    return isLocationObject(target.object);
  }
  return false;
}

export const safeRedirect: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description:
        "Disallow unvalidated dynamic URLs or protocol-relative paths in redirect calls and location assignments.",
    },
    messages: {
      unsafeRedirect:
        "Redirect target is not a static relative path or validated redirect URL; use a static path starting with '/' (not '//') or validate the target with safeRedirectUrl(...).",
    },
    schema: [],
  },
  create(context) {
    return {
      CallExpression(node) {
        const callee = unwrapExpression(node.callee);
        if (callee?.type !== "MemberExpression") return;
        const propName = getMemberPropertyName(callee);
        if (propName === undefined) return;

        const args = node.arguments ?? [];
        if (args.length === 0) return;

        if (propName === "redirect") {
          const receiver = unwrapExpression(callee.object);
          const receiverName =
            receiver?.type === "MemberExpression" ? getMemberPropertyName(receiver) : getIdentifierName(receiver);
          if (receiverName === undefined || !REDIRECT_RECEIVERS.has(receiverName)) return;

          // Handle Express/Fastify `res.redirect(302, url)` as well as `c.redirect(url, 302)`.
          const first = unwrapExpression(args[0]);
          const urlArg =
            args.length >= 2 && first?.type === "Literal" && typeof first.value === "number" ? args[1] : args[0];

          if (urlArg !== undefined && !isSafeRedirectTarget(urlArg)) {
            context.report({ node: urlArg, messageId: "unsafeRedirect" });
          }
          return;
        }

        if (LOCATION_METHODS.has(propName) && isLocationObject(callee.object)) {
          const urlArg = args[0];
          if (urlArg !== undefined && !isSafeRedirectTarget(urlArg)) {
            context.report({ node: urlArg, messageId: "unsafeRedirect" });
          }
        }
      },
      AssignmentExpression(node) {
        if (node.operator !== "=") return;
        if (!isLocationHrefTarget(node.left)) return;
        const rhs = node.right;
        if (rhs !== null && rhs !== undefined && !isSafeRedirectTarget(rhs)) {
          context.report({ node: rhs, messageId: "unsafeRedirect" });
        }
      },
    };
  },
};
