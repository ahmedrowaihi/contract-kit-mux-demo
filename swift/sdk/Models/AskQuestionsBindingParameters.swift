import Foundation

public struct AskQuestionsBindingParameters: Codable {
    public let questions: [AskQuestionsBindingParameters_Questions]
    public let languageCode: String?
    public let maxFreeFormAnswerLength: Int?

    public init(
        questions: [AskQuestionsBindingParameters_Questions],
        languageCode: String? = nil,
        maxFreeFormAnswerLength: Int? = nil
    ) {
        self.questions = questions
        self.languageCode = languageCode
        self.maxFreeFormAnswerLength = maxFreeFormAnswerLength
    }

    enum CodingKeys: String, CodingKey {
        case questions
        case languageCode = "language_code"
        case maxFreeFormAnswerLength = "max_free_form_answer_length"
    }
}
