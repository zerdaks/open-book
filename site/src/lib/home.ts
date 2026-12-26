// What the home page shows, from internal/pages/home.go.
export interface Home {
  books: Book[];
  counts: Record<"people" | "places" | "groups" | "events" | "periods", number>;
}

interface Book {
  name: string;
  chapters: { number: number; href: string }[];
}
