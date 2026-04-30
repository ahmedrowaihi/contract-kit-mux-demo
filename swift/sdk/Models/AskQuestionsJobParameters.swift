import Foundation

public struct AskQuestionsJobParameters: Codable {
    public let assetId: String
    public let questions: [AskQuestionsJobParameters_Questions]
    public let languageCode: String?

    public init(
        assetId: String,
        questions: [AskQuestionsJobParameters_Questions],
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
