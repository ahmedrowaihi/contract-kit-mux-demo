import Foundation

public struct BaseWebhookEvent_Attempts: Codable {
    public let webhookId: Int?
    public let responseStatusCode: Int?
    public let responseHeaders: [String: String]?
    public let responseBody: String?
    public let maxAttempts: Int?
    public let id: String?
    public let createdAt: Date?
    public let address: String?

    public init(
        webhookId: Int? = nil,
        responseStatusCode: Int? = nil,
        responseHeaders: [String: String]? = nil,
        responseBody: String? = nil,
        maxAttempts: Int? = nil,
        id: String? = nil,
        createdAt: Date? = nil,
        address: String? = nil
    ) {
        self.webhookId = webhookId
        self.responseStatusCode = responseStatusCode
        self.responseHeaders = responseHeaders
        self.responseBody = responseBody
        self.maxAttempts = maxAttempts
        self.id = id
        self.createdAt = createdAt
        self.address = address
    }

    enum CodingKeys: String, CodingKey {
        case webhookId = "webhook_id"
        case responseStatusCode = "response_status_code"
        case responseHeaders = "response_headers"
        case responseBody = "response_body"
        case maxAttempts = "max_attempts"
        case id
        case createdAt = "created_at"
        case address
    }
}
