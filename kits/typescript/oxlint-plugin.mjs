// The TypeScript kit's own oxlint rules, for what no built-in rule and no type
// can see. oxlint loads this file through jsPlugins in .oxlintrc.json; the
// rules use the ESLint rule API that oxlint's JS plugins implement.

// A date and time with no offset: Date reads it in the machine's time zone.
const localDateTime = /^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?$/;
// What Date reads the same on every machine: a date alone (read as UTC), or
// a date and time with Z or an offset.
const fixedDate = /^\d{4}-\d{2}-\d{2}(?:T\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?(?:Z|[+-]\d{2}:\d{2}))?$/;

// An export name that marks a second way kept beside the first.
const secondWay = /(?:.(?:Legacy|Old|Deprecated)|[a-z\d]V(?:[2-9]|[1-9]\d+))$|^(?:legacy|deprecated)(?:[A-Z_]|$)/;

// The matchers that compare the value under test with an expected one.
const comparing = new Set(["toBe", "toEqual", "toStrictEqual", "toMatchObject", "toContain", "toContainEqual", "toHaveLength"]);

/** The text of a string literal, or of a template with no expressions. */
function stringValue(node) {
  if (node?.type === "Literal" && typeof node.value === "string") return node.value;
  if (node?.type === "TemplateLiteral" && node.expressions.length === 0) return node.quasis[0].value.cooked;
  return undefined;
}

function isConstant(node) {
  return node?.type === "Literal" || (node?.type === "TemplateLiteral" && node.expressions.length === 0);
}

/** The identifier a chain such as a.b.c starts from, or undefined. */
function rootName(node) {
  let current = node;
  while (current?.type === "MemberExpression") current = current.object;
  return current?.type === "Identifier" ? current.name : undefined;
}

/** The expect(...) call a matcher call hangs from: expect(a).not.toBe(b). */
function expectCall(callee) {
  let current = callee.object;
  while (current?.type === "MemberExpression") current = current.object;
  if (current?.type !== "CallExpression") return undefined;
  const name = current.callee.type === "MemberExpression" ? rootName(current.callee) : current.callee.name;
  return name === "expect" ? current : undefined;
}

const noLocalDateString = {
  meta: {
    type: "problem",
    docs: { description: "Refuse date strings that Date reads in the machine's time zone." },
    messages: {
      local: "Date reads {{text}} in the machine's time zone: add Z or an offset such as +02:00.",
      parsed: "Date reads {{text}} differently by machine: write an ISO date, or a date and time with Z or an offset.",
    },
    schema: [],
  },
  create(context) {
    const check = (node) => {
      const text = stringValue(node);
      if (text !== undefined && localDateTime.test(text)) {
        context.report({ node, messageId: "local", data: { text } });
        return true;
      }
      return false;
    };
    const parsed = (node) => {
      const arg = node.arguments[0];
      const text = stringValue(arg);
      if (node.arguments.length === 1 && text !== undefined && !fixedDate.test(text) && !localDateTime.test(text)) {
        context.report({ node: arg, messageId: "parsed", data: { text } });
      }
    };
    return {
      Literal: check,
      TemplateLiteral: check,
      NewExpression(node) {
        if (node.callee.type === "Identifier" && node.callee.name === "Date") parsed(node);
      },
      CallExpression(node) {
        const { callee } = node;
        if (
          callee.type === "MemberExpression" &&
          callee.object.type === "Identifier" &&
          callee.object.name === "Date" &&
          callee.property.type === "Identifier" &&
          callee.property.name === "parse"
        ) {
          parsed(node);
        }
      },
    };
  },
};

const noSecondWay = {
  meta: {
    type: "problem",
    docs: { description: "Refuse a second way kept beside the first: @deprecated, and exports named Legacy, Old or V2." },
    messages: {
      deprecated: "@deprecated keeps the old way beside the new one: move its callers and delete it in the same change.",
      name: "{{name}} names a second way beside the first: move the callers to one, delete the other, and name what is left for what it does.",
    },
    schema: [],
  },
  create(context) {
    const reportName = (node, name) => {
      if (secondWay.test(name)) context.report({ node, messageId: "name", data: { name } });
    };
    const declared = (node) => {
      if (!node) return;
      if (node.id?.type === "Identifier") reportName(node.id, node.id.name);
      for (const d of node.declarations ?? []) {
        if (d.id.type === "Identifier") reportName(d.id, d.id.name);
      }
    };
    return {
      Program() {
        for (const comment of context.sourceCode.getAllComments()) {
          if (comment.type === "Block" && comment.value.startsWith("*") && /@deprecated\b/.test(comment.value)) {
            context.report({ loc: comment.loc, messageId: "deprecated" });
          }
        }
      },
      ExportNamedDeclaration(node) {
        declared(node.declaration);
        for (const s of node.specifiers ?? []) {
          const name = s.exported.type === "Identifier" ? s.exported.name : s.exported.value;
          reportName(s.exported, name);
        }
      },
      ExportDefaultDeclaration(node) {
        declared(node.declaration);
      },
    };
  },
};

const noUnfailableTest = {
  meta: {
    type: "problem",
    docs: { description: "Refuse assertions that cannot fail: a constant under test, or a constant the test restates." },
    messages: {
      constant: "expect() is given a constant, so the assertion cannot fail: pass the value the code computes.",
      restated:
        "This asserts that {{name}} equals the value written in the test: it restates the code and cannot catch a bug. Test the behaviour {{name}} drives.",
    },
    schema: [],
  },
  create(context) {
    const imported = new Set();
    return {
      ImportDeclaration(node) {
        for (const s of node.specifiers) imported.add(s.local.name);
      },
      CallExpression(node) {
        const { callee } = node;
        if (callee.type !== "MemberExpression" || callee.property.type !== "Identifier") return;
        const call = expectCall(callee);
        if (!call) return;
        const actual = call.arguments[0];
        if (isConstant(actual)) {
          context.report({ node: actual, messageId: "constant" });
          return;
        }
        const name = rootName(actual);
        const expected = node.arguments[0];
        const literal = isConstant(expected) || expected?.type === "ObjectExpression" || expected?.type === "ArrayExpression";
        if (name !== undefined && imported.has(name) && comparing.has(callee.property.name) && literal) {
          context.report({ node: actual, messageId: "restated", data: { name: context.sourceCode.getText(actual) } });
        }
      },
    };
  },
};

export default {
  meta: { name: "kit" },
  rules: {
    "no-local-date-string": noLocalDateString,
    "no-second-way": noSecondWay,
    "no-unfailable-test": noUnfailableTest,
  },
};
