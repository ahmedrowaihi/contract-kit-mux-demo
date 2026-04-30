import Foundation

public struct CreateTranslateCaptionsJobRequest: Codable {
    public let passthrough: String?
    public let parameters: TranslateCaptionsJobParameters

    public init(
        passthrough: String? = nil,
        parameters: TranslateCaptionsJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
