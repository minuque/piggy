import { rankEntries, type Environment, type SearchEntry } from "@piggy/environment"

const LISTING_TTL_MS = 5_000

export class FileListings {
  private readonly listings = new Map<string, Promise<SearchEntry[]>>()

  constructor(private readonly env: Pick<Environment, "search">) {}

  async search(root: string, query: string): Promise<SearchEntry[]> {
    return rankEntries(await this.listing(root), query)
  }

  private listing(root: string): Promise<SearchEntry[]> {
    const known = this.listings.get(root)
    if (known) return known
    const listing = this.env.search(root, "", { limit: Number.POSITIVE_INFINITY })
    const forget = () => this.listings.delete(root)

    this.listings.set(root, listing)
    listing.then(() => setTimeout(forget, LISTING_TTL_MS).unref(), forget)
    return listing
  }
}
