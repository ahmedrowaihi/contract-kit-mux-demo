import Foundation

public struct WebhookTranslateCaptionsJob_Directive: Codable {
    public let id: String
    public let runId: String

    public init(
        id: String,
        runId: String
    ) {
        self.id = id
        self.runId = runId
    }

    enum CodingKeys: String, CodingKey {
        case id
        case runId = "run_id"
    }
}
