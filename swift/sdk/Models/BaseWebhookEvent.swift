import Foundation

public struct BaseWebhookEvent: Codable {
    public let type: String
    public let id: String
    public let createdAt: Date
    public let object: BaseWebhookEvent_Object
    public let environment: BaseWebhookEvent_Environment
    public let attempts: [BaseWebhookEvent_Attempts]
    public let requestId: String?
    public let accessor: String?
    public let accessorSource: String?

    public init(
        type: String,
        id: String,
        createdAt: Date,
        object: BaseWebhookEvent_Object,
        environment: BaseWebhookEvent_Environment,
        attempts: [BaseWebhookEvent_Attempts],
        requestId: String? = nil,
        accessor: String? = nil,
        accessorSource: String? = nil
    ) {
        self.type = type
        self.id = id
        self.createdAt = createdAt
        self.object = object
        self.environment = environment
        self.attempts = attempts
        self.requestId = requestId
        self.accessor = accessor
        self.accessorSource = accessorSource
    }

    enum CodingKeys: String, CodingKey {
        case type
        case id
        case createdAt = "created_at"
        case object
        case environment
        case attempts
        case requestId = "request_id"
        case accessor
        case accessorSource = "accessor_source"
    }
}
