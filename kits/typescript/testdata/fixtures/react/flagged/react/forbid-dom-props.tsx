export function Preview({ html }: { html: string }) {
  return <iframe title="Preview" sandbox="" srcDoc={html} />;
}
