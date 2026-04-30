import Foundation

public struct AskQuestionsJobParameters_Questions: Codable {
    public let question: String
    public let answerOptions: [String]?

    public init(
        question: String,
        answerOptions: [String]? = nil
    ) {
        self.question = question
        self.answerOptions = answerOptions
    }

    enum CodingKeys: String, CodingKey {
        case question
        case answerOptions = "answer_options"
    }
}
