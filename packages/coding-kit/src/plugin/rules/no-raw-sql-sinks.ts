import {
  getIdentifierName,
  getMemberPropertyName,
  isStaticString,
  unwrapExpression,
  type AstNode,
  type RuleModule,
} from "../ast.ts";

const RAW_SQL_RECEIVERS = new Set(["sql", "Prisma", "knex", "kysely"]);
const QUERY_SINK_METHODS = new Set(["query", "execute", "exec", "prepare", "unsafe"]);

const SQL_CLAUSE_PATTERNS: readonly RegExp[] = [
  /\bSELECT\b[\s\S]+\bFROM\b/,
  /\bselect\s+(?:\*|[\w."`]+(?:\s*,\s*[\w."`]+)*)\s+from\b/i,
  /\bINSERT\s+INTO\b/i,
  /\bUPDATE\b[\s\S]+\bSET\b/,
  /\bDELETE\s+FROM\b/i,
  /\b(?:CREATE|DROP|ALTER|TRUNCATE)\s+(?:TABLE|INDEX|VIEW|SCHEMA|DATABASE)\b/i,
];

const LOOSE_SQL_VERB_IN_SINK = /\b(?:SELECT|INSERT|UPDATE|DELETE|WITH|CREATE|DROP|ALTER|TRUNCATE)\b/i;

function isRawSqlCall(call: AstNode): boolean {
  const callee = unwrapExpression(call.callee);
  if (callee?.type !== "MemberExpression") return false;
  const method = getMemberPropertyName(callee);
  if (method === "raw") {
    const obj = unwrapExpression(callee.object);
    const receiver = obj?.type === "MemberExpression" ? getMemberPropertyName(obj) : getIdentifierName(obj);
    return receiver !== undefined && RAW_SQL_RECEIVERS.has(receiver);
  }
  return method === "unsafe";
}

function isQuerySinkCall(call: AstNode): boolean {
  const callee = unwrapExpression(call.callee);
  if (callee?.type !== "MemberExpression") return false;
  const method = getMemberPropertyName(callee);
  return method !== undefined && QUERY_SINK_METHODS.has(method);
}

function looksLikeSqlTemplate(node: AstNode, insideSink: boolean): boolean {
  const combined = (node.quasis ?? []).map((q) => q.value.cooked ?? q.value.raw).join(" $EXPR ");
  if (insideSink && LOOSE_SQL_VERB_IN_SINK.test(combined)) {
    return true;
  }
  return SQL_CLAUSE_PATTERNS.some((pattern) => pattern.test(combined));
}

export const noRawSqlSinks: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description: "Disallow dynamic arguments to sql.raw() and untagged template interpolation in SQL queries.",
    },
    messages: {
      dynamicRawSql:
        "Do not pass a dynamic expression to raw SQL builders, which enables SQL injection; use a parameterized sql`...` tagged template or a static literal.",
      interpolatedSql:
        "Do not interpolate runtime values into a raw SQL template string; use a parameterized sql`...` tagged template or bound query parameters.",
    },
    schema: [],
  },
  create(context) {
    return {
      CallExpression(node) {
        if (!isRawSqlCall(node)) return;
        const firstArg = node.arguments?.[0];
        if (firstArg === undefined) return;
        if (!isStaticString(firstArg)) {
          context.report({ node, messageId: "dynamicRawSql" });
        }
      },
      TemplateLiteral(node) {
        if ((node.expressions?.length ?? 0) === 0) return;
        const parent = node.parent;
        if (parent?.type === "TaggedTemplateExpression") return;

        // Avoid double-reporting when already caught by the sql.raw() / *.unsafe() check.
        if (parent?.type === "CallExpression" && parent.arguments?.[0] === node && isRawSqlCall(parent)) {
          return;
        }

        const insideSink =
          parent?.type === "CallExpression" && parent.arguments?.[0] === node && isQuerySinkCall(parent);

        if (looksLikeSqlTemplate(node, insideSink)) {
          context.report({ node, messageId: "interpolatedSql" });
        }
      },
    };
  },
};
