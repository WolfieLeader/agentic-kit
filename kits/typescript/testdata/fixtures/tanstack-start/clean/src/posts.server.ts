import "@tanstack/react-start/server-only";

export interface Post {
  id: string;
  title: string;
}

export async function findPosts(limit: number): Promise<Post[]> {
  const response = await fetch(`https://posts.example/api?limit=${limit}`);
  return (await response.json()) as Post[];
}
