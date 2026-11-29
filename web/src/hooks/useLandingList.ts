import { useEffect, useState } from 'react';

/** Loads a landing list; undefined while loading. */
export default function useLandingList<T>(load: () => Promise<T[]>) {
  const [items, setItems] = useState<T[]>();
  useEffect(() => {
    let active = true;
    load().then((list) => active && setItems(list));
    return () => {
      active = false;
    };
  }, [load]);
  return items;
}
