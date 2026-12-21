import { graphql } from "@/generated";

// Auth-sensitive — callers MUST pass `revalidate: 0` to gqlFetch.
export const OnboardingStartQuery = graphql(`
  query OnboardingStart($first: Int!) {
    me {
      id
      displayName
    }
    masterCatalog(first: $first) {
      edges {
        cursor
        node {
          id
          ...CatalogDeckFields
        }
      }
      totalCount
    }
  }
`);

// Matching MyCardgroupNode avoids a cache refetch after seeding.
export const SeedDefaultStartersMutation = graphql(`
  mutation SeedDefaultStarterCardgroups {
    seedDefaultStarterCardgroups {
      cardgroups {
        id
        name
        updatedAt
      }
    }
  }
`);
