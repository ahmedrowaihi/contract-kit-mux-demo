import Foundation

public struct ModerateBinding: Codable {
    public let referenceId: String
    public let workflow: ModerateBinding_Workflow
    public let inputs: [String]?
    public let params: ModerateBindingParameters?

    public init(
        referenceId: String,
        workflow: ModerateBinding_Workflow,
        inputs: [String]? = nil,
        params: ModerateBindingParameters? = nil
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
