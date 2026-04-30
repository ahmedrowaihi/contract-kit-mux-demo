import Foundation

public struct CreateGenerateChaptersJobRequest: Codable {
    public let passthrough: String?
    public let parameters: GenerateChaptersJobParameters

    public init(
        passthrough: String? = nil,
        parameters: GenerateChaptersJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
