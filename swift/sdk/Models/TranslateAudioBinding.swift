import Foundation

public struct TranslateAudioBinding: Codable {
    public let referenceId: String
    public let workflow: TranslateAudioBinding_Workflow
    public let inputs: [String]?
    public let params: TranslateAudioBindingParameters

    public init(
        referenceId: String,
        workflow: TranslateAudioBinding_Workflow,
        inputs: [String]? = nil,
        params: TranslateAudioBindingParameters
    ) {
        self.referenceId = referenceId
        self.workflow = workflow
        self.inputs = inputs
        self.params = params
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case workflow
        case inputs
        case params
    }
}
