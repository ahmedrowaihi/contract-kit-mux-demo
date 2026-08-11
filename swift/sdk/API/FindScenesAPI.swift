import Foundation

public protocol FindScenesAPI {
    /// POST /robots/v0/jobs/find-scenes
    func createFindScenesJob(
        body: CreateFindScenesJobRequest,
        options: RequestOptions
    ) async throws -> FindScenesJobResponse

    /// POST /robots/v0/jobs/find-scenes
    func createFindScenesJobWithResponse(
        body: CreateFindScenesJobRequest,
        options: RequestOptions
    ) async throws -> (FindScenesJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/find-scenes/{JOB_ID}
    func getFindScenesJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> FindScenesJobResponse

    /// GET /robots/v0/jobs/find-scenes/{JOB_ID}
    func getFindScenesJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (FindScenesJobResponse, HTTPURLResponse)
}
