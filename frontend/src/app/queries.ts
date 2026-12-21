import { graphql } from "@/generated";

// This query requires authorization, so pass revalidate: 0 to gqlFetch.
export const MeWithLastViewedQuery = graphql(`
  query MeWithLastViewed {
    me {
      id
      displayName
      lastViewedCardgroup {
        id
      }
    }
    myCardgroupsConnection(first: 1) {
      totalCount
    }
  }
`);
