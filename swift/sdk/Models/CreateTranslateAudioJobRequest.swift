import Foundation

public struct CreateTranslateAudioJobRequest: Codable {
    public let passthrough: String?
    public let parameters: TranslateAudioJobParameters

    public init(
        passthrough: String? = nil,
        parameters: TranslateAudioJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
