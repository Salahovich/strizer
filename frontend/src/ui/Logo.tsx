/** Three blocks of a drive, and one that leaves. */
export function Logo({ size }: { size: number }) {
  return (
    <svg className="logo" width={size} height={size} viewBox="0 0 24 24" aria-hidden>
      <path
        className="logo-stays"
        d="M4.6 7h3.8A2.6 2.6 0 0 1 11 9.6v1.8a1.6 1.6 0 0 0 1.6 1.6h1.8a2.6 2.6 0 0 1 2.6 2.6v3.8a2.6 2.6 0 0 1-2.6 2.6H4.6A2.6 2.6 0 0 1 2 19.4V9.6A2.6 2.6 0 0 1 4.6 7Z"
      />
      <rect className="logo-goes" x="14" y="2" width="8" height="8" rx="2.4" />
    </svg>
  )
}
