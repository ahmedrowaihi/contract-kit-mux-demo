import Foundation

public struct ListAssetsResponse: Codable {
    public let nextCursor: String
    public let data: [Asset]

    public init(
        nextCursor: String,
        data: [Asset]
    ) {
        self.nextCursor = nextCursor
        self.data = data
    }

    enum CodingKeys: String, CodingKey {
        case nextCursor = "next_cursor"
        case data
    }
}
