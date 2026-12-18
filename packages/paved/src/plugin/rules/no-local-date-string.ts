import {
  getIdentifierName,
  getMemberPropertyName,
  getStringValue,
  unwrapExpression,
  type AstNode,
  type RuleModule,
} from "../ast.ts";

// A date and time with no offset: Date parses it in the host machine's local time zone.
const LOCAL_DATE_TIME = /^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?$/;
// Unambiguous across machines: date-only (UTC) or ISO date-time with Z or explicit offset.
const FIXED_DATE = /^\d{4}-\d{2}-\d{2}(?:T\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?(?:Z|[+-]\d{2}:\d{2}))?$/;

export const noLocalDateString: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description: "Disallow date-time literals without a timezone offset and non-ISO strings passed to Date.",
    },
    messages: {
      local:
        "Date parses '{{text}}' in the machine's local time zone; add a 'Z' suffix or an explicit offset such as '+02:00'.",
      parsed:
        "Date parses '{{text}}' inconsistently across machines; pass an ISO date (YYYY-MM-DD) or an ISO timestamp with 'Z' or an explicit offset.",
    },
    schema: [],
  },
  create(context) {
    const checkLiteral = (node: AstNode): void => {
      const text = getStringValue(node);
      if (text !== undefined && LOCAL_DATE_TIME.test(text)) {
        context.report({ node, messageId: "local", data: { text } });
      }
    };

    const checkDateInput = (node: AstNode): void => {
      const args = node.arguments ?? [];
      if (args.length !== 1) return;
      const arg = args[0];
      if (arg === undefined) return;
      const text = getStringValue(arg);
      if (text !== undefined && !FIXED_DATE.test(text) && !LOCAL_DATE_TIME.test(text)) {
        context.report({ node: arg, messageId: "parsed", data: { text } });
      }
    };

    return {
      Literal: checkLiteral,
      TemplateLiteral: checkLiteral,
      NewExpression(node) {
        if (getIdentifierName(unwrapExpression(node.callee)) === "Date") {
          checkDateInput(node);
        }
      },
      CallExpression(node) {
        const callee = unwrapExpression(node.callee);
        if (
          callee?.type === "MemberExpression" &&
          getIdentifierName(unwrapExpression(callee.object)) === "Date" &&
          getMemberPropertyName(callee) === "parse"
        ) {
          checkDateInput(node);
        }
      },
    };
  },
};
