// Original silhouettes share a wide base so they stay readable on small screens.
const shapes: Record<string, string> = {
  p: "M17 33 Q22 28 21 22 A8 8 0 1 1 29 22 Q28 28 33 33 Z",
  r: "M15 34 L17 20 12 16 V7 H18 V12 H22 V7 H28 V12 H32 V7 H38 V16 L33 20 35 34 Z M17 20 H33",
  n: "M11 35 Q11 25 24 20 L19 18 11 22 7 17 17 7 16 3 23 6 Q40 7 38 35 Z M24 10 Q34 15 33 28 M16 13 H18",
  b: "M13 34 Q23 28 18 26 Q8 19 25 7 L28 10 22 19 30 12 Q40 22 31 26 Q28 30 37 34 Z M18 26 H31",
  k: "M14 34 L12 25 Q2 9 21 16 L25 20 29 16 Q48 9 38 25 L36 34 Z M25 20 V3 M19 8 H31 M12 25 H38",
  q: "M14 34 L8 12 18 21 16 8 23 19 25 5 28 19 34 8 32 21 42 12 36 34 Z M13 28 H37",
};
export function Piece({ code }: { code: string }) {
  const dark = code === code.toLowerCase();
  const kind = code.toLowerCase();
  return (
    <svg
      viewBox="0 0 50 50"
      aria-hidden="true"
      fill={dark ? "#23232c" : "#fffaf0"}
      stroke="#191923"
      strokeWidth="2"
      strokeLinejoin="round"
      strokeLinecap="round"
    >
      <path d={shapes[kind]} />
      <path d="M14 34 H36 L40 41 Q41 44 38 44 H12 Q9 44 10 41Z" />
      <path
        stroke={dark ? "#bbb6b5" : "#564f4b"}
        strokeWidth="1.5"
        d="M14 39H36"
      />
      {dark && (
        <path
          stroke="#eee8d8"
          strokeWidth="1.5"
          d={
            (
              {
                n: "M16 13H18 M24 10 Q34 15 33 28",
                k: "M15 25H35",
                q: "M15 28H35",
                r: "M18 20H32",
                b: "M22 19L29 10 M19 26H31",
              } as Record<string, string>
            )[kind]
          }
        />
      )}
    </svg>
  );
}
