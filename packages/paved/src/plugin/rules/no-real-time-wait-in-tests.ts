import { getMemberPropertyName, isGlobalOrBareIdentifier, unwrapExpression, type RuleModule } from "../ast.ts";

const TIMER_GLOBALS = ["setTimeout", "setInterval"] as const;

export const noRealTimeWaitInTests: RuleModule = {
  meta: {
    type: "problem",
    docs: {
      description: "Disallow real-time timers and sleeps in tests to prevent flakiness and slow suites.",
    },
    messages: {
      realTimeWait:
        "Avoid real-time waits ('{{name}}') in tests, which cause flakiness and slow suites; use fake timers (vi.useFakeTimers()), deterministic condition waits, or Effect TestClock instead.",
    },
    schema: [],
  },
  create(context) {
    return {
      CallExpression(node) {
        for (const timer of TIMER_GLOBALS) {
          if (isGlobalOrBareIdentifier(node.callee, timer)) {
            context.report({
              node,
              messageId: "realTimeWait",
              data: { name: timer },
            });
            return;
          }
        }

        const callee = unwrapExpression(node.callee);
        if (callee?.type === "MemberExpression") {
          const method = getMemberPropertyName(callee);
          if (method === "waitForTimeout" || method === "setTimeout" || method === "setInterval") {
            context.report({
              node,
              messageId: "realTimeWait",
              data: { name: method },
            });
          }
        }
      },
    };
  },
};
