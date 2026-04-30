import Foundation

public struct CreateAskQuestionsJobRequest: Codable {
    public let passthrough: String?
    public let parameters: AskQuestionsJobParameters

    public init(
        passthrough: String? = nil,
        parameters: AskQuestionsJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
