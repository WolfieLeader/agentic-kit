import {
  getIdentifierName,
  getMemberPropertyName,
  isNullishOrEmpty,
  unwrapExpression,
  type AstNode,
  type RuleModule,
} from "../ast.ts";

const EQUALITY_OPERATORS = new Set(["===", "!==", "==", "!="]);

const SECRET_SINGLE_WORDS = new Set(["secret", "token", "password", "passwd", "signature", "hmac", "digest"]);

const SECRET_COMPOUND_PAIRS: readonly (readonly [string, string])[] = [
  ["api", "key"],
  ["auth", "header"],
  ["signing", "key"],
  ["private", "key"],
  ["access", "key"],
];

const EXCLUDED_SUFFIX_WORDS = new Set([
  "tokens",
  "secrets",
  "passwords",
  "signatures",
  "keys",
  "digests",
  "count",
  "length",
  "len",
  "size",
  "limit",
  "max",
  "min",
  "index",
  "idx",
  "type",
  "kind",
  "name",
  "id",
  "label",
  "prefix",
  "suffix",
  "format",
  "source",
  "scope",
  "status",
  "state",
  "path",
  "ref",
  "version",
  "alg",
  "algorithm",
  "policy",
  "field",
  "ttl",
  "expiry",
  "expires",
]);

const NON_SECRET_TOKEN_QUALIFIERS = new Set([
  "page",
  "continuation",
  "cursor",
  "sync",
  "resume",
  "scroll",
  "cancel",
  "cancellation",
  "abort",
  "ast",
  "lex",
  "lexer",
  "syntax",
  "design",
  "color",
  "theme",
  "css",
  "prompt",
  "completion",
  "input",
  "output",
  "max",
  "min",
]);

function splitNameIntoWords(raw: string): string[] {
  const spaced = raw
    .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
    .replace(/([A-Z]+)([A-Z][a-z])/g, "$1 $2")
    .replace(/[^a-zA-Z0-9]+/g, " ")
    .trim();
  if (spaced.length === 0) return [];
  return spaced.toLowerCase().split(/\s+/);
}

function isExplicitlyNonSecretToken(name: string): boolean {
  const words = splitNameIntoWords(name);
  if (words.length === 0) return false;
  const wordSet = new Set(words);
  if (!wordSet.has("token")) return false;
  return words.some((word) => NON_SECRET_TOKEN_QUALIFIERS.has(word));
}

function isSecretLikeName(name: string): boolean {
  const words = splitNameIntoWords(name);
  if (words.length === 0) return false;

  const last = words[words.length - 1];
  if (last !== undefined && EXCLUDED_SUFFIX_WORDS.has(last)) return false;

  const wordSet = new Set(words);
  if (wordSet.has("token")) {
    for (const word of words) {
      if (NON_SECRET_TOKEN_QUALIFIERS.has(word)) return false;
    }
  }

  for (const word of words) {
    if (SECRET_SINGLE_WORDS.has(word)) return true;
  }

  for (let i = 0; i < words.length - 1; i += 1) {
    const a = words[i];
    const b = words[i + 1];
    for (const [first, second] of SECRET_COMPOUND_PAIRS) {
      if (a === first && b === second) return true;
    }
  }

  return false;
}

function extractComparableName(node: AstNode | null | undefined): string | undefined {
  const target = unwrapExpression(node);
  if (target === undefined) return undefined;
  const ident = getIdentifierName(target);
  if (ident !== undefined) return ident;
  if (target.type === "MemberExpression") {
    return getMemberPropertyName(target);
  }
  return undefined;
}

function isBenignComparisonOperand(node: AstNode | null | undefined): boolean {
  const target = unwrapExpression(node);
  if (target === undefined) return true;
  if (isNullishOrEmpty(target)) return true;
  if (target.type === "Literal" && (typeof target.value === "boolean" || typeof target.value === "number")) {
    return true;
  }
  if (target.type === "UnaryExpression" && target.operator === "typeof") {
    return true;
  }
  return false;
}

export const noPlainSecretCompare: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description: "Disallow plain equality operators when comparing secrets, tokens, passwords, or signatures.",
    },
    messages: {
      plainCompare:
        "Do not compare secret value '{{name}}' with '{{operator}}', which leaks timing information; compare equal-length buffers with crypto.timingSafeEqual.",
    },
    schema: [],
  },
  create(context) {
    return {
      BinaryExpression(node) {
        if (node.operator === undefined || !EQUALITY_OPERATORS.has(node.operator)) return;
        if (isBenignComparisonOperand(node.left) || isBenignComparisonOperand(node.right)) return;

        const leftName = extractComparableName(node.left);
        const rightName = extractComparableName(node.right);

        if (
          (leftName !== undefined && isExplicitlyNonSecretToken(leftName)) ||
          (rightName !== undefined && isExplicitlyNonSecretToken(rightName))
        ) {
          return;
        }

        if (leftName !== undefined && isSecretLikeName(leftName)) {
          context.report({
            node,
            messageId: "plainCompare",
            data: { name: leftName, operator: node.operator },
          });
          return;
        }

        if (rightName !== undefined && isSecretLikeName(rightName)) {
          context.report({
            node,
            messageId: "plainCompare",
            data: { name: rightName, operator: node.operator },
          });
        }
      },
    };
  },
};
