export function clothVar(id: number): string {
  const index = ((id - 1) % 5 + 5) % 5 + 1;
  return `var(--cloth-${index})`;
}
