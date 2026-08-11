import Foundation

public struct BaseWebhookEvent: Codable {
    public let type: String
    public let id: String
    public let createdAt: Date
    public let object: BaseWebhookEvent_Object
    public let environment: BaseWebhookEvent_Environment
    public let attempts: [BaseWebhookEvent_Attempts]

    public init(
        type: String,
        id: String,
        createdAt: Date,
        object: BaseWebhookEvent_Object,
        environment: BaseWebhookEvent_Environment,
        attempts: [BaseWebhookEvent_Attempts]
    ) {
        self.type = type
        self.id = id
        self.createdAt = createdAt
        self.object = object
        self.environment = environment
        self.attempts = attempts
    }

    enum CodingKeys: String, CodingKey {
        case type
        case id
        case createdAt = "created_at"
        case object
        case environment
        case attempts
    }
}
