import Foundation

public struct IncidentNotificationRule: Codable {
    public let status: String
    public let rules: [NotificationRule]
    public let propertyId: String
    public let id: String
    public let action: String

    public init(
        status: String,
        rules: [NotificationRule],
        propertyId: String,
        id: String,
        action: String
    ) {
        self.status = status
        self.rules = rules
        self.propertyId = propertyId
        self.id = id
        self.action = action
    }

    enum CodingKeys: String, CodingKey {
        case status
        case rules
        case propertyId = "property_id"
        case id
        case action
    }
}
