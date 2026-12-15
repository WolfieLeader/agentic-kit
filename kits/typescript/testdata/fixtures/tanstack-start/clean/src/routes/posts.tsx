import { queryOptions, useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { listPosts } from "../posts.functions";

const postsQuery = queryOptions({ queryKey: ["posts"], queryFn: () => listPosts({ data: {} }) });

export const Route = createFileRoute("/posts")({
  loader: ({ context }) => context.queryClient.query(postsQuery),
  component: PostsPage,
});

// A named component: hooks in an inline arrow here are reported by react/rules-of-hooks.
function PostsPage() {
  const { data: posts } = useSuspenseQuery(postsQuery);

  return (
    <ul>
      {posts.map((post) => (
        <li key={post.id}>{post.title}</li>
      ))}
    </ul>
  );
}
