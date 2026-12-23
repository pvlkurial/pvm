"use client";
import { useEffect, useState } from "react";
import { cn } from "@/lib/utils";

/** December 1st up to and including January 6th. */
function isChristmasSeason(date: Date): boolean {
  const month = date.getMonth();
  return month === 11 || (month === 0 && date.getDate() <= 6);
}

/**
 * A hat to put on things over Christmas; renders nothing the rest of the year.
 * Position it from a `relative` parent. It hops when a `group` parent is hovered.
 */
export function SantaHat({ className }: { className?: string }) {
  // Checked in the browser, as pages built ahead of time would keep the date
  // they were built on.
  const [inSeason, setInSeason] = useState(false);
  useEffect(() => setInSeason(isChristmasSeason(new Date())), []);

  if (!inSeason) return null;

  return (
    <span aria-hidden className={cn("pointer-events-none absolute", className)}>
      <svg
        viewBox="0 0 50 40"
        className="block w-full origin-bottom transition-transform duration-300 ease-[cubic-bezier(0.34,1.8,0.64,1)] group-hover:-translate-y-1 group-hover:-rotate-6 motion-reduce:transition-none"
      >
        <path
          d="M8 30C9 16 17 4 28 4.5c10 .5 15 9 16 19-4-4-8-6-11.500-5.500C35.500 22 37 26 38.500 31Z"
          fill="#c03a30"
        />
        <path
          d="M32.500 18c-2.500-3.500-5.500-5-9-4.500"
          fill="none"
          stroke="#8f2820"
          strokeWidth="1.600"
          strokeLinecap="round"
        />
        <path
          d="M6 28c-3 1-2.500 7.500.5 8.500 10-3 22-3 32.500.8 3.500-.8 3.500-6.800.8-8.300C29 25.500 16 25.500 6 28Z"
          fill="#efe9dc"
        />
        <path
          d="M44.500 21.500c3-.3 5 1.800 4.700 4.500-.2 2.800-2.200 4.300-4.900 4-2.600-.2-4.200-2-4-4.500.2-2.300 1.800-3.800 4.200-4Z"
          fill="#efe9dc"
        />
      </svg>
    </span>
  );
}
