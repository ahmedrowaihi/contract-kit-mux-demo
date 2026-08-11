import Foundation

public struct CreateGeneratePremiumCaptionsJobRequest: Codable {
    public let passthrough: String?
    public let parameters: GeneratePremiumCaptionsJobParameters

    public init(
        passthrough: String? = nil,
        parameters: GeneratePremiumCaptionsJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
