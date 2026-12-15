import { createServerFn } from "@tanstack/react-start";
import * as z from "zod/mini";
import { findPosts } from "./posts.server";

const ListPosts = z.object({ limit: z.optional(z.int().check(z.positive())) });

export const listPosts = createServerFn({ method: "GET" })
  .validator(ListPosts)
  .handler(({ data }) => findPosts(data.limit ?? 20));
