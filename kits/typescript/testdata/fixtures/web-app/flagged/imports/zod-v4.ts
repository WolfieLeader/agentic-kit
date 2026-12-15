import { z } from "zod/v4";

export const Email = z.string().email();
