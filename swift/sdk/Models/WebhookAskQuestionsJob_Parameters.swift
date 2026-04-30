import Foundation

public struct WebhookAskQuestionsJob_Parameters: Codable {
    public let assetId: String
    public let questions: [WebhookAskQuestionsJob_Parameters_Questions]
    public let languageCode: String?

    public init(
        assetId: String,
        questions: [WebhookAskQuestionsJob_Parameters_Questions],
        languageCode: String? = nil
    ) {
        self.assetId = assetId
        self.questions = questions
        self.languageCode = languageCode
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case questions
        case languageCode = "language_code"
    }
}
