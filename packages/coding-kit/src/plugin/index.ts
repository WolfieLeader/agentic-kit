import type { CodingKitPlugin, RuleModule } from "./ast.ts";
import { drizzleNoOuterDbInTx } from "./rules/drizzle-no-outer-db-in-tx.ts";
import { drizzleWriteNeedsWhere } from "./rules/drizzle-write-needs-where.ts";
import { effectErrorChannel } from "./rules/effect-error-channel.ts";
import { effectPipe } from "./rules/effect-pipe.ts";
import { envOnlyInConfig } from "./rules/env-only-in-config.ts";
import { noDynamicRegexp } from "./rules/no-dynamic-regexp.ts";
import { noJsonParseCast } from "./rules/no-json-parse-cast.ts";
import { noJunkDrawerFolders } from "./rules/no-junk-drawer-folders.ts";
import { noLocalDateString } from "./rules/no-local-date-string.ts";
import { noModuleState } from "./rules/no-module-state.ts";
import { noPlainSecretCompare } from "./rules/no-plain-secret-compare.ts";
import { noRawSqlSinks } from "./rules/no-raw-sql-sinks.ts";
import { noRealTimeWaitInTests } from "./rules/no-real-time-wait-in-tests.ts";
import { noUnfailableTest } from "./rules/no-unfailable-test.ts";
import { noZoomLock } from "./rules/no-zoom-lock.ts";
import { reactEffectDiscipline } from "./rules/react-effect-discipline.ts";
import { requireCatchBinding } from "./rules/require-catch-binding.ts";
import { requireFetchDeadline } from "./rules/require-fetch-deadline.ts";
import { safeRedirect } from "./rules/safe-redirect.ts";
import { structuredLogs } from "./rules/structured-logs.ts";

export type {
  AstNode,
  AstPosition,
  AstSourceLocation,
  AstTemplateElement,
  CodingKitPlugin,
  RuleContext,
  RuleDocs,
  RuleMeta,
  RuleModule,
  RuleReportDescriptor,
  RuleSourceCode,
  RuleVisitor,
} from "./ast.ts";

export const codingKitRules: Readonly<Record<string, RuleModule>> = {
  "no-local-date-string": noLocalDateString,
  "no-unfailable-test": noUnfailableTest,
  "require-fetch-deadline": requireFetchDeadline,
  "no-plain-secret-compare": noPlainSecretCompare,
  "no-dynamic-regexp": noDynamicRegexp,
  "safe-redirect": safeRedirect,
  "no-real-time-wait-in-tests": noRealTimeWaitInTests,
  "no-module-state": noModuleState,
  "env-only-in-config": envOnlyInConfig,
  "drizzle-no-outer-db-in-tx": drizzleNoOuterDbInTx,
  "drizzle-write-needs-where": drizzleWriteNeedsWhere,
  "no-raw-sql-sinks": noRawSqlSinks,
  "effect-pipe": effectPipe,
  "effect-error-channel": effectErrorChannel,
  "structured-logs": structuredLogs,
  "require-catch-binding": requireCatchBinding,
  "no-junk-drawer-folders": noJunkDrawerFolders,
  "no-json-parse-cast": noJsonParseCast,
  "react-effect-discipline": reactEffectDiscipline,
  "no-zoom-lock": noZoomLock,
};

export const codingKitPlugin: CodingKitPlugin = {
  meta: {
    name: "coding-kit",
  },
  rules: codingKitRules,
};

export default codingKitPlugin;
