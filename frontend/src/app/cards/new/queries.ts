import { graphql } from "@/generated";

export const CardsNewBootstrapQuery = graphql(`
  query CardsNewBootstrap($first: Int!) {
    me {
      id
      lastViewedCardgroup {
        id
      }
    }
    myCardgroupsConnection(first: $first) {
      edges {
        node {
          id
          name
        }
      }
    }
  }
`);
