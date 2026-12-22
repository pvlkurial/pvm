"use client";
import { useEffect, useState } from "react";
import { motion } from "framer-motion";
import { SiPatreon } from "react-icons/si";
import { patreonService, Supporter } from "@/services/patreon.service";

const SUPPORTER_COLOR = "#FFFFFF";
const PLAYER_COLOR = "#5EB8E8";

export function ContributorsSection() {
  // null until loaded, so the names fade in together and in order.
  const [supporters, setSupporters] = useState<Supporter[] | null>(null);

  useEffect(() => {
    let cancelled = false;
    patreonService
      .getSupporters()
      .catch(() => [])
      .then((result) => {
        if (!cancelled) setSupporters(result);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const contributors = supporters && [
    ...supporters.map(({ id, name }) => ({ id, name, color: SUPPORTER_COLOR })),
    { id: "player", name: "You, the player", color: PLAYER_COLOR },
  ];

  return (
    <section className="mx-auto w-full max-w-5xl px-6 py-14">
      <div className="flex items-center gap-3 border-t-2 border-border-strong pt-4">
        <h2 className="font-display text-display-m">Contributors</h2>
        <SiPatreon className="text-[#FF424D]" />
      </div>

      <div className="mt-8 flex min-h-7 flex-wrap gap-x-6 gap-y-3">
        {contributors?.map(({ id, name, color }, index) => (
          <motion.span
            key={id}
            className="text-body-l"
            style={{ color }}
            initial={{ opacity: 0, y: 6 }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true }}
            transition={{ duration: 0.4, delay: index * 0.04 }}
          >
            {name}
          </motion.span>
        ))}
      </div>
    </section>
  );
}
