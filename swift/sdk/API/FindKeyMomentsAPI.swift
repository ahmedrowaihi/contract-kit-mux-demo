import Foundation

public protocol FindKeyMomentsAPI {
    /// POST /robots/v0/jobs/find-key-moments
    func createFindKeyMomentsJob(
        body: CreateFindKeyMomentsJobRequest,
        options: RequestOptions
    ) async throws -> FindKeyMomentsJobResponse

    /// POST /robots/v0/jobs/find-key-moments
    func createFindKeyMomentsJobWithResponse(
        body: CreateFindKeyMomentsJobRequest,
        options: RequestOptions
    ) async throws -> (FindKeyMomentsJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/find-key-moments/{JOB_ID}
    func getFindKeyMomentsJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> FindKeyMomentsJobResponse

    /// GET /robots/v0/jobs/find-key-moments/{JOB_ID}
    func getFindKeyMomentsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (FindKeyMomentsJobResponse, HTTPURLResponse)
}
