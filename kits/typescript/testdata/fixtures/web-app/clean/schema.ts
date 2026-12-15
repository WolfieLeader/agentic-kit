import * as z from "zod/mini";

// A page served with a Content-Security-Policy that has no 'unsafe-eval' turns off zod's
// eval probe before it defines a schema.
z.config({ jitless: true });

export const Signup = z.object({
  email: z.email(),
  name: z.string().check(z.minLength(1), z.maxLength(80)),
});

export type Signup = z.infer<typeof Signup>;
