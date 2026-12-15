import useSWR from "swr";

export function Profile() {
  const { data } = useSWR<{ name: string }>("/api/me");
  return <p>{data?.name}</p>;
}
