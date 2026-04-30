import Foundation

public struct WebhookAskQuestionsJob_Outputs_Answers: Codable {
    public let question: String
    public let answer: String?
    public let confidence: Double
    public let reasoning: String
    public let skipped: Bool

    public init(
        question: String,
        answer: String?,
        confidence: Double,
        reasoning: String,
        skipped: Bool
    ) {
        self.question = question
        self.answer = answer
        self.confidence = confidence
        self.reasoning = reasoning
        self.skipped = skipped
    }
}
