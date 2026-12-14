export function RakeMark({ size = 32 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 32 32"
      fill="none"
      aria-label="HackaFarm"
      className="shrink-0"
    >
      <rect width="32" height="32" rx="8" fill="#14181F" />
      <path d="M16 5.5V15.5" stroke="#FFFFFF" strokeWidth="2.5" strokeLinecap="round" />
      <path d="M7.5 15.5H24.5" stroke="#FF4F00" strokeWidth="2.6" strokeLinecap="round" />
      <path
        d="M8 16V25.5M12 16V25.5M16 16V25.5M20 16V25.5M24 16V25.5"
        stroke="#FF4F00"
        strokeWidth="2.2"
        strokeLinecap="round"
      />
    </svg>
  );
}
