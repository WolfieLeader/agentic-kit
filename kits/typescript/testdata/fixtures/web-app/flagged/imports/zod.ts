import { z } from "zod";

export const Email = z.string().email();
