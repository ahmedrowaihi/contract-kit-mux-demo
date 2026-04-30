import Foundation

public struct ListRealTimeDimensionsResponse_Data: Codable {
    public let name: String
    public let displayName: String

    public init(
        name: String,
        displayName: String
    ) {
        self.name = name
        self.displayName = displayName
    }

    enum CodingKeys: String, CodingKey {
        case name
        case displayName = "display_name"
    }
}
