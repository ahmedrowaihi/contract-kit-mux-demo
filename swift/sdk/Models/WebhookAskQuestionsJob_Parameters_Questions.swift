import Foundation

public struct WebhookAskQuestionsJob_Parameters_Questions: Codable {
    public let question: String
    public let answerOptions: [String]?
    public let freeFormReply: Bool?

    public init(
        question: String,
        answerOptions: [String]? = nil,
        freeFormReply: Bool? = nil
    ) {
        self.question = question
        self.answerOptions = answerOptions
        self.freeFormReply = freeFormReply
    }

    enum CodingKeys: String, CodingKey {
        case question
        case answerOptions = "answer_options"
        case freeFormReply = "free_form_reply"
    }
}
