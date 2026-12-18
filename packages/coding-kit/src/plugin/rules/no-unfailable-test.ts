import {
  getIdentifierName,
  getMemberPropertyName,
  getRootIdentifierName,
  isConstantLiteral,
  unwrapExpression,
  type AstNode,
  type RuleModule,
} from "../ast.ts";

const COMPARING_MATCHERS = new Set([
  "toBe",
  "toEqual",
  "toStrictEqual",
  "toMatchObject",
  "toContain",
  "toContainEqual",
  "toHaveLength",
]);

function findExpectCall(callee: AstNode): AstNode | undefined {
  let current = unwrapExpression(callee.object);
  while (current?.type === "MemberExpression") {
    current = unwrapExpression(current.object);
  }
  if (current?.type !== "CallExpression") return undefined;
  const callCallee = unwrapExpression(current.callee);
  const name =
    callCallee?.type === "MemberExpression" ? getRootIdentifierName(callCallee) : getIdentifierName(callCallee);
  return name === "expect" ? current : undefined;
}

function isLiteralExpected(node: AstNode | undefined): boolean {
  const target = unwrapExpression(node);
  if (target === undefined) return false;
  if (isConstantLiteral(target)) return true;
  if (target.type === "ObjectExpression" || target.type === "ArrayExpression") return true;
  if (
    target.type === "UnaryExpression" &&
    (target.operator === "-" || target.operator === "+") &&
    isConstantLiteral(target.argument)
  ) {
    return true;
  }
  return false;
}

export const noUnfailableTest: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description:
        "Disallow test assertions on constant values or imported constants compared directly against literals.",
    },
    messages: {
      constant:
        "expect() receives a constant value so this assertion cannot fail; pass the value computed by the code under test.",
      restated:
        "This asserts that '{{name}}' equals a literal written in the test, which restates the constant rather than testing behavior; test the behavior '{{name}}' drives.",
    },
    schema: [],
  },
  create(context) {
    const imported = new Set<string>();

    return {
      ImportDeclaration(node) {
        for (const specifier of node.specifiers ?? []) {
          const localName = getIdentifierName(specifier.local);
          if (localName !== undefined) imported.add(localName);
        }
      },
      CallExpression(node) {
        const callee = unwrapExpression(node.callee);
        if (callee?.type !== "MemberExpression") return;
        const matcherName = getMemberPropertyName(callee);
        if (matcherName === undefined) return;

        const expectCall = findExpectCall(callee);
        if (expectCall === undefined) return;

        const actual = expectCall.arguments?.[0];
        if (actual === undefined) return;

        if (isConstantLiteral(actual)) {
          context.report({ node: actual, messageId: "constant" });
          return;
        }

        const root = getRootIdentifierName(actual);
        const expected = node.arguments?.[0];
        if (
          root !== undefined &&
          imported.has(root) &&
          COMPARING_MATCHERS.has(matcherName) &&
          isLiteralExpected(expected)
        ) {
          context.report({
            node: actual,
            messageId: "restated",
            data: { name: context.sourceCode.getText(actual) },
          });
        }
      },
    };
  },
};
