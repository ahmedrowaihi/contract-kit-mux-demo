import Foundation

public struct IncidentBreakdown: Codable {
    public let value: String
    public let name: String
    public let id: String

    public init(
        value: String,
        name: String,
        id: String
    ) {
        self.value = value
        self.name = name
        self.id = id
    }
}
