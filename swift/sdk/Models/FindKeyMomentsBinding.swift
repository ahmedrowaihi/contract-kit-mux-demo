import Foundation

public struct FindKeyMomentsBinding: Codable {
    public let referenceId: String
    public let workflow: FindKeyMomentsBinding_Workflow
    public let inputs: [String]?
    public let params: FindKeyMomentsBindingParameters?

    public init(
        referenceId: String,
        workflow: FindKeyMomentsBinding_Workflow,
        inputs: [String]? = nil,
        params: FindKeyMomentsBindingParameters? = nil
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
