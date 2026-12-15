// Local time: each call marked "want" must be reported, and no other line.
const at = new Date(0);

export const local = [
  at.getHours(), // want: typescript(no-deprecated)
  at.getDate(), // want: typescript(no-deprecated)
  at.getTimezoneOffset(), // want: typescript(no-deprecated)
  at.setMinutes(5), // want: typescript(no-deprecated)
  at.toLocaleString(), // want: typescript(no-deprecated)
  at.toLocaleDateString("en", { dateStyle: "short" }), // want: typescript(no-deprecated)
  at.toDateString(), // want: typescript(no-deprecated)
  new Date(2026, 0, 1), // want: typescript(no-deprecated)
  new Intl.DateTimeFormat("en"), // want: typescript(no-deprecated)
  Temporal.Now.plainDateISO(), // want: typescript(no-deprecated)
  new Date("2026-01-01T10:00"), // want: kit(no-local-date-string)
  Date.parse("Jan 1 2026"), // want: kit(no-local-date-string)
];

export const startsAt = "2026-03-04 05:06:07"; // want: kit(no-local-date-string)

export const utc = [
  at.getUTCHours(),
  at.setUTCMinutes(5),
  at.toISOString(),
  at.toLocaleString("en", { timeZone: "UTC" }),
  new Date(Date.UTC(2026, 0, 1)),
  new Date(),
  new Date("2026-01-01"),
  new Date("2026-01-01T10:00:00Z"),
  new Date("2026-01-01T10:00:00+02:00"),
  new Intl.DateTimeFormat("en", { timeZone: "Europe/Paris" }),
  Temporal.Now.plainDateISO("UTC"),
  Temporal.Now.instant(),
];
